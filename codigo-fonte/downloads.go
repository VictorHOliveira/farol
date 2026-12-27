package main

import (
	"archive/tar"
	"archive/zip"
	"bufio"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"hash"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

type Tarefa struct {
	ID       int     `json:"id"`
	Nome     string  `json:"nome"`
	Chave    string  `json:"chave"`
	Estado   string  `json:"estado"` // fila, baixando, conferindo, pronto, erro, cancelado
	Total    int64   `json:"total"`
	Baixado  int64   `json:"baixado"`
	Vel      float64 `json:"velocidade"`
	Erro     string  `json:"erro"`
	Nota     string  `json:"nota"`
	fazer    func(context.Context, *Tarefa) error
	cancelar context.CancelFunc
}

// Fila baixa um item por vez: pendrives sofrem com gravações simultâneas.
type Fila struct {
	app *App
	mu  sync.Mutex
	ts  []*Tarefa
	sin chan struct{}
	seq int
	// obras novas esperando a fila esvaziar: abrir a biblioteca durante uma
	// gravação grande estoura o tempo limite em pendrives lentos
	religar bool
}

func novaFila(a *App) *Fila {
	f := &Fila{app: a, sin: make(chan struct{}, 1)}
	go f.rodar()
	return f
}

func (f *Fila) lista() []Tarefa {
	f.mu.Lock()
	defer f.mu.Unlock()
	r := []Tarefa{}
	for _, t := range f.ts {
		c := *t
		c.fazer, c.cancelar = nil, nil
		r = append(r, c)
	}
	return r
}

func (f *Fila) por(nome, chave string, total int64, fazer func(context.Context, *Tarefa) error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	for _, t := range f.ts {
		if t.Chave == chave && (t.Estado == "fila" || t.Estado == "baixando" || t.Estado == "conferindo") {
			return
		}
	}
	f.seq++
	f.ts = append(f.ts, &Tarefa{ID: f.seq, Nome: nome, Chave: chave, Estado: "fila", Total: total, fazer: fazer})
	select {
	case f.sin <- struct{}{}:
	default:
	}
}

func (f *Fila) mudar(fn func()) { f.mu.Lock(); fn(); f.mu.Unlock() }

func (f *Fila) cancelar(id int) {
	f.mudar(func() {
		for _, t := range f.ts {
			if t.ID == id && t.Estado == "fila" {
				t.Estado = "cancelado"
			} else if t.ID == id && t.cancelar != nil {
				t.cancelar()
			}
		}
	})
}

func (f *Fila) pararTudo() {
	for _, t := range f.lista() {
		f.cancelar(t.ID)
	}
}

func (f *Fila) rodar() {
	for range f.sin {
		for {
			var t *Tarefa
			ctx, cancel := context.WithCancel(context.Background())
			f.mudar(func() {
				for _, x := range f.ts {
					if x.Estado == "fila" {
						t = x
						t.Estado, t.cancelar = "baixando", cancel
						return
					}
				}
			})
			if t == nil {
				cancel()
				f.mudar(func() {
					if f.religar {
						f.religar = false
						go f.app.ligarKiwix()
					}
				})
				break
			}
			err := t.fazer(ctx, t)
			f.mudar(func() {
				t.cancelar, t.Vel = nil, 0
				switch {
				case err == nil:
					t.Estado = "pronto"
				case ctx.Err() != nil:
					t.Estado = "cancelado"
				default:
					t.Estado, t.Erro = "erro", explicar(err)
				}
			})
			cancel()
		}
	}
}

func explicar(err error) string {
	s := err.Error()
	l := strings.ToLower(s)
	if strings.Contains(l, "file too large") || strings.Contains(l, "file size limit") {
		return "O pendrive está em FAT32, que não aceita arquivos acima de 4 GB. Reformate em exFAT."
	}
	if strings.Contains(l, "no space left") || strings.Contains(l, "not enough space") {
		return "Acabou o espaço no pendrive."
	}
	return s
}

const max4G = 4<<30 - 1

func (f *Fila) cabe(tam int64) error {
	livre, _ := espacoDisco(f.app.base)
	if tam > max4G && ehFAT32(f.app.base) {
		return errors.New("O pendrive está em FAT32, que não aceita arquivos acima de 4 GB. Reformate em exFAT.")
	}
	if tam > 0 && livre > 0 && tam+64<<20 > livre {
		return fmt.Errorf("Falta espaço: precisa de %.1f GB e há %.1f GB livres.", float64(tam)/1e9, float64(livre)/1e9)
	}
	return nil
}

var esperaBase = 2 * time.Second

// baixar grava em dest+".parcial" e retoma de onde parou, mesmo depois de
// fechar o programa. sha é opcional.
func (f *Fila) baixar(ctx context.Context, t *Tarefa, u, dest, sha string) error {
	if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
		return err
	}
	parcial := dest + ".parcial"
	var falha error
	for tent := 0; tent < 8; {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		antes := tamanho(parcial)
		fim, err := f.pedaco(ctx, t, u, parcial)
		if fim {
			falha = nil
			break
		}
		if err == nil {
			err = errors.New("a conexão caiu")
		}
		var d *definitivo
		if errors.As(err, &d) {
			return err
		}
		falha = err
		if tamanho(parcial) > antes {
			tent = 0 // houve progresso, continua insistindo
		}
		tent++
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(time.Duration(tent) * esperaBase):
		}
	}
	if falha != nil {
		return falha
	}
	if sha != "" {
		f.mudar(func() { t.Estado = "conferindo" })
		h, err := somar(ctx, parcial)
		if err != nil {
			return err
		}
		if !strings.EqualFold(h, sha) {
			_ = os.Remove(parcial)
			return errors.New("O arquivo chegou corrompido e foi descartado. Tente de novo.")
		}
	}
	return os.Rename(parcial, dest)
}

type definitivo struct{ error }

func tamanho(p string) int64 {
	if i, err := os.Stat(p); err == nil {
		return i.Size()
	}
	return 0
}

func (f *Fila) pedaco(ctx context.Context, t *Tarefa, u, parcial string) (bool, error) {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	ja := tamanho(parcial)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return false, &definitivo{err}
	}
	req.Header.Set("User-Agent", "Farol/"+versao)
	if ja > 0 {
		req.Header.Set("Range", fmt.Sprintf("bytes=%d-", ja))
	}
	r, err := cliente.Do(req)
	if err != nil {
		return false, semInternet(err)
	}
	defer r.Body.Close()
	modo := os.O_CREATE | os.O_WRONLY
	total := int64(-1)
	switch r.StatusCode {
	case 200:
		ja = 0
		modo |= os.O_TRUNC
		total = r.ContentLength
	case 206:
		var ini, fim int64
		if n, _ := fmt.Sscanf(r.Header.Get("Content-Range"), "bytes %d-%d/%d", &ini, &fim, &total); n < 3 || ini != ja {
			_ = os.Remove(parcial)
			return false, errors.New("retomada recusada, recomeçando")
		}
		modo |= os.O_APPEND
	case 416:
		var tot int64
		if n, _ := fmt.Sscanf(r.Header.Get("Content-Range"), "bytes */%d", &tot); n == 1 && tot == ja {
			return true, nil
		}
		_ = os.Remove(parcial)
		return false, errors.New("retomada recusada, recomeçando")
	case 404, 403, 401, 410:
		return false, &definitivo{fmt.Errorf("o arquivo não está disponível no servidor (erro %d)", r.StatusCode)}
	default:
		return false, fmt.Errorf("o servidor respondeu %d", r.StatusCode)
	}
	if total > 0 {
		if err := f.cabe(total - ja); err != nil {
			return false, &definitivo{err}
		}
		if total > max4G && ehFAT32(f.app.base) {
			return false, &definitivo{f.cabe(total)}
		}
	}
	out, err := os.OpenFile(parcial, modo, 0o644)
	if err != nil {
		return false, &definitivo{err}
	}
	defer out.Close()
	f.mudar(func() {
		t.Baixado = ja
		if total > 0 {
			t.Total = total
		}
	})
	vigia := time.AfterFunc(60*time.Second, cancel) // conexão muda por 60 s
	defer vigia.Stop()
	buf := make([]byte, 1<<20)
	marca, bytes := time.Now(), int64(0)
	for {
		n, e := r.Body.Read(buf)
		if n > 0 {
			vigia.Reset(60 * time.Second)
			if _, err := out.Write(buf[:n]); err != nil {
				return false, &definitivo{err}
			}
			ja += int64(n)
			bytes += int64(n)
			if d := time.Since(marca); d > time.Second {
				v := float64(bytes) / d.Seconds()
				f.mudar(func() { t.Baixado, t.Vel = ja, v })
				marca, bytes = time.Now(), 0
			}
		}
		if e == io.EOF {
			break
		}
		if e != nil {
			return false, e
		}
	}
	f.mudar(func() { t.Baixado = ja })
	if err := out.Sync(); err != nil {
		return false, &definitivo{err}
	}
	return total < 0 || ja == total, nil
}

func somar(ctx context.Context, p string) (string, error) {
	x, err := os.Open(p)
	if err != nil {
		return "", err
	}
	defer x.Close()
	var h hash.Hash = sha256.New()
	buf := make([]byte, 1<<20)
	for {
		if ctx.Err() != nil {
			return "", ctx.Err()
		}
		n, e := x.Read(buf)
		h.Write(buf[:n])
		if e == io.EOF {
			return hex.EncodeToString(h.Sum(nil)), nil
		}
		if e != nil {
			return "", e
		}
	}
}

// ---------- motores ----------

func nomeExe(motor, plat string) string {
	n := map[string]string{"kiwix": "kiwix-serve", "llama": "llama-server", "pmtiles": "pmtiles"}[motor]
	if strings.HasPrefix(plat, "windows") {
		n += ".exe"
	}
	return n
}

func (a *App) acharMotor(motor, plat string) string {
	alvo, r := nomeExe(motor, plat), ""
	_ = filepath.WalkDir(a.caminho("dados", "motores", plat, motor), func(p string, d os.DirEntry, err error) error {
		if err == nil && !d.IsDir() && d.Name() == alvo {
			r = p
			return filepath.SkipAll
		}
		return nil
	})
	return r
}

func acharAsset(b []byte, re *regexp.Regexp) (u, sha string, err error) {
	var rs []struct {
		Assets []struct {
			Name   string `json:"name"`
			URL    string `json:"browser_download_url"`
			Digest string `json:"digest"`
		} `json:"assets"`
	}
	if err := json.Unmarshal(b, &rs); err != nil {
		return "", "", err
	}
	for _, r := range rs { // da versão mais nova para a mais antiga
		for _, x := range r.Assets {
			if re.MatchString(x.Name) {
				return x.URL, strings.TrimPrefix(x.Digest, "sha256:"), nil
			}
		}
	}
	return "", "", errors.New("não achei uma versão deste motor para o seu sistema")
}

func numeros(s string) []int {
	var r []int
	for _, x := range regexp.MustCompile(`\d+`).FindAllString(s, -1) {
		n, _ := strconv.Atoi(x)
		r = append(r, n)
	}
	return r
}

func maisNovo(a, b string) bool {
	x, y := numeros(a), numeros(b)
	for i := 0; i < len(x) && i < len(y); i++ {
		if x[i] != y[i] {
			return x[i] > y[i]
		}
	}
	return len(x) > len(y)
}

func (a *App) urlMotor(ctx context.Context, motor string, pl *Plataforma) (u, sha string, err error) {
	switch motor {
	case "kiwix":
		b, err := pegar(ctx, urlKiwixMotores, 4<<20)
		if err != nil {
			return "", "", err
		}
		re := regexp.MustCompile(`href="(?:\./)?(kiwix-tools_` + pl.kiwix + `-(\d[\d.]*(?:-\d+)?)\.(?:zip|tar\.gz))"`)
		ms := re.FindAllStringSubmatch(string(b), -1)
		if len(ms) == 0 {
			return "", "", errors.New("não achei o kiwix-tools para este sistema")
		}
		sort.SliceStable(ms, func(i, j int) bool { return maisNovo(ms[i][2], ms[j][2]) })
		return urlKiwixMotores + ms[0][1], "", nil
	case "llama":
		b, err := pegar(ctx, urlLlama, 32<<20)
		if err != nil {
			return "", "", err
		}
		return acharAsset(b, regexp.MustCompile(`^llama-.*-bin-`+pl.llama+`$`))
	case "pmtiles":
		b, err := pegar(ctx, urlPmtiles, 8<<20)
		if err != nil {
			return "", "", err
		}
		return acharAsset(b, regexp.MustCompile(`(?i)pmtiles.*`+pl.pmtiles+`\.(zip|tar\.gz)$`))
	}
	return "", "", errors.New("motor desconhecido")
}

func (f *Fila) porMotor(motor, plat string) {
	pl := acharPlataforma(plat)
	if pl == nil || f.app.acharMotor(motor, plat) != "" {
		return
	}
	nome := map[string]string{"kiwix": "Leitor da biblioteca", "llama": "Motor da IA", "pmtiles": "Cortador de mapas"}[motor]
	f.por(nome+" ("+pl.Nome+")", "motor:"+motor+":"+plat, 0, func(ctx context.Context, t *Tarefa) error {
		return f.instalarMotor(ctx, t, motor, pl)
	})
}

func (f *Fila) instalarMotor(ctx context.Context, t *Tarefa, motor string, pl *Plataforma) error {
	a := f.app
	if a.acharMotor(motor, pl.id) != "" {
		return nil
	}
	u, sha, err := a.urlMotor(ctx, motor, pl)
	if err != nil {
		return err
	}
	pac := a.caminho("dados", "motores", path.Base(u))
	if err := f.baixar(ctx, t, u, pac, sha); err != nil {
		return err
	}
	f.mudar(func() { t.Estado = "conferindo" })
	defer os.Remove(pac)
	final := a.caminho("dados", "motores", pl.id, motor)
	tmp := final + ".novo"
	_ = os.RemoveAll(tmp)
	if err := extrair(pac, tmp); err != nil {
		_ = os.RemoveAll(tmp)
		return err
	}
	_ = os.RemoveAll(final)
	if err := os.Rename(tmp, final); err != nil {
		return err
	}
	if a.acharMotor(motor, pl.id) == "" {
		_ = os.RemoveAll(final)
		return errors.New("o pacote baixado não tem o programa esperado")
	}
	if motor == "kiwix" && pl.id == plataforma() {
		f.mudar(func() { f.religar = true })
	}
	return nil
}

func destinoSeguro(dir, nome string) (string, error) {
	n := filepath.FromSlash(strings.ReplaceAll(nome, `\`, "/"))
	n = strings.TrimPrefix(filepath.Clean(n), "."+string(filepath.Separator))
	if !filepath.IsLocal(n) {
		return "", errors.New("pacote com caminho suspeito: " + nome)
	}
	return filepath.Join(dir, n), nil
}

func escrever(dest string, r io.Reader) error {
	if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
		return err
	}
	o, err := os.OpenFile(dest, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o755)
	if err != nil {
		return err
	}
	_, err = io.Copy(o, r)
	if e := o.Close(); err == nil {
		err = e
	}
	return err
}

func extrair(pac, dir string) error {
	if strings.HasSuffix(pac, ".zip") {
		z, err := zip.OpenReader(pac)
		if err != nil {
			return err
		}
		defer z.Close()
		for _, e := range z.File {
			if e.FileInfo().IsDir() {
				continue
			}
			d, err := destinoSeguro(dir, e.Name)
			if err != nil {
				return err
			}
			r, err := e.Open()
			if err != nil {
				return err
			}
			err = escrever(d, r)
			r.Close()
			if err != nil {
				return err
			}
		}
		return nil
	}
	x, err := os.Open(pac)
	if err != nil {
		return err
	}
	defer x.Close()
	g, err := gzip.NewReader(bufio.NewReader(x))
	if err != nil {
		return err
	}
	// exFAT não tem atalhos simbólicos, e os pacotes de Mac e Linux usam
	// muitos (libX.so -> libX.so.1). Aqui eles viram cópias.
	atalhos := map[string]string{}
	t := tar.NewReader(g)
	for {
		h, err := t.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return err
		}
		if h.Typeflag != tar.TypeReg && h.Typeflag != tar.TypeSymlink && h.Typeflag != tar.TypeLink {
			continue
		}
		d, err := destinoSeguro(dir, h.Name)
		if err != nil {
			return err
		}
		switch h.Typeflag {
		case tar.TypeReg:
			if err := escrever(d, t); err != nil {
				return err
			}
		case tar.TypeSymlink:
			alvo, err := destinoSeguro(dir, path.Join(path.Dir(h.Name), h.Linkname))
			if err != nil {
				return err
			}
			atalhos[d] = alvo
		case tar.TypeLink:
			alvo, err := destinoSeguro(dir, h.Linkname)
			if err != nil {
				return err
			}
			atalhos[d] = alvo
		}
	}
	for d, alvo := range atalhos {
		for i := 0; i < 8 && atalhos[alvo] != ""; i++ {
			alvo = atalhos[alvo]
		}
		o, err := os.Open(alvo)
		if err != nil {
			continue // atalho para algo que não veio no pacote
		}
		err = escrever(d, o)
		o.Close()
		if err != nil {
			return err
		}
	}
	return nil
}

// ---------- mapas ----------

type Regiao struct {
	Nome string     `json:"nome"`
	Zoom int        `json:"zoom"`
	Bbox [4]float64 `json:"bbox"`
}

func (r Regiao) valida() error {
	b := r.Bbox
	if !nomeSeguro(r.Nome) {
		return errors.New("Use só letras, números e espaços no nome do mapa.")
	}
	if r.Zoom < 1 || r.Zoom > 15 || b[0] < -180 || b[2] > 180 || b[1] < -86 || b[3] > 86 || b[0] >= b[2] || b[1] >= b[3] {
		return errors.New("Área de mapa inválida.")
	}
	return nil
}

func mapaMaisNovo(ctx context.Context) (string, error) {
	var ult error
	for d := 0; d <= 8; d++ {
		u := urlMapaMundo + time.Now().UTC().AddDate(0, 0, -d).Format("20060102") + ".pmtiles"
		c, cancel := context.WithTimeout(ctx, 30*time.Second)
		req, _ := http.NewRequestWithContext(c, http.MethodGet, u, nil)
		req.Header.Set("Range", "bytes=0-6")
		r, err := cliente.Do(req)
		if err != nil {
			cancel()
			ult = semInternet(err)
			continue
		}
		b, _ := io.ReadAll(io.LimitReader(r.Body, 7))
		r.Body.Close()
		cancel()
		if r.StatusCode < 300 && string(b) == "PMTiles" {
			return u, nil
		}
		ult = errors.New("não achei uma versão recente do mapa-múndi no servidor")
	}
	return "", ult
}

var reTam = regexp.MustCompile(`archive size of ([\d.]+) ([kMGT]?B)`)

func tamanhoDoCorte(s string) int64 {
	m := reTam.FindStringSubmatch(s)
	if m == nil {
		return 0
	}
	n, _ := strconv.ParseFloat(m[1], 64)
	return int64(n * map[string]float64{"B": 1, "kB": 1e3, "MB": 1e6, "GB": 1e9, "TB": 1e12}[m[2]])
}

func (f *Fila) porMapa(r Regiao) {
	f.porMotor("pmtiles", plataforma())
	dest := f.app.caminho("mapas", r.Nome+".pmtiles")
	f.por("Mapa: "+r.Nome, "mapa:"+r.Nome, 0, func(ctx context.Context, t *Tarefa) error {
		exe := f.app.acharMotor("pmtiles", plataforma())
		if exe == "" {
			return errors.New("O cortador de mapas não foi instalado. Veja o erro dele acima e tente de novo.")
		}
		u, err := mapaMaisNovo(ctx)
		if err != nil {
			return err
		}
		tmp := dest + ".parcial"
		_ = os.Remove(tmp)
		args := []string{"extract", u, tmp, fmt.Sprintf("--bbox=%f,%f,%f,%f", r.Bbox[0], r.Bbox[1], r.Bbox[2], r.Bbox[3]), fmt.Sprintf("--maxzoom=%d", r.Zoom)}
		f.mudar(func() { t.Nota = "calculando o tamanho" })
		s, err := rodar(ctx, exe, append(args, "--dry-run")...)
		if err != nil {
			return err
		}
		tam := tamanhoDoCorte(s)
		if err := f.cabe(tam); err != nil {
			return err
		}
		f.mudar(func() { t.Total, t.Nota = tam, "" })
		parar := make(chan struct{})
		go func() {
			ant, q := int64(0), time.Now()
			for {
				select {
				case <-parar:
					return
				case <-time.After(time.Second):
					n := tamanho(tmp)
					v := float64(n-ant) / time.Since(q).Seconds()
					ant, q = n, time.Now()
					f.mudar(func() { t.Baixado, t.Vel = n, v })
				}
			}
		}()
		_, err = rodar(ctx, exe, args...)
		close(parar)
		if err != nil {
			_ = os.Remove(tmp)
			return err
		}
		f.mudar(func() { t.Baixado = tamanho(tmp) })
		return os.Rename(tmp, dest)
	})
}

func rodar(ctx context.Context, exe string, args ...string) (string, error) {
	if runtime.GOOS != "windows" {
		_ = os.Chmod(exe, 0o755)
	}
	c := exec.CommandContext(ctx, exe, args...)
	semJanela(c)
	b, err := c.CombinedOutput()
	s := string(b)
	if err != nil {
		if ctx.Err() != nil {
			return s, ctx.Err()
		}
		l := strings.Split(strings.TrimSpace(s), "\n")
		return s, fmt.Errorf("o cortador de mapas falhou: %s", l[len(l)-1])
	}
	return s, nil
}

// ---------- pedido do usuário ----------

func (a *App) apiBaixar(w http.ResponseWriter, r *http.Request) {
	var q struct {
		Itens []string `json:"itens"`
		Mapas []Regiao `json:"mapas"`
	}
	if json.NewDecoder(r.Body).Decode(&q) != nil {
		erroHTTP(w, 400, "pedido inválido")
		return
	}
	for _, m := range q.Mapas {
		if err := m.valida(); err != nil {
			erroHTTP(w, 400, err.Error())
			return
		}
	}
	var itens []*Item
	for _, id := range q.Itens {
		if p := strings.Split(id, ":"); p[0] == "motor" {
			if len(p) != 3 || acharPlataforma(p[2]) == nil || (p[1] != "kiwix" && p[1] != "llama") {
				erroHTTP(w, 400, "motor desconhecido")
				return
			}
			continue
		}
		it, err := a.cat.achar(r.Context(), id)
		if err != nil {
			erroHTTP(w, 400, err.Error())
			return
		}
		itens = append(itens, it)
	}
	for _, id := range q.Itens {
		if p := strings.Split(id, ":"); p[0] == "motor" {
			a.fila.porMotor(p[1], p[2])
		}
	}
	for _, it := range itens {
		a.fila.porItem(*it)
	}
	for _, m := range q.Mapas {
		a.fila.porMapa(m)
	}
	responder(w, true)
}

func (f *Fila) porItem(it Item) {
	a := f.app
	motor, dir := "kiwix", "biblioteca"
	if it.Tipo == "ia" {
		motor, dir = "llama", "modelos-ia"
	}
	f.porMotor(motor, plataforma())
	dest := a.caminho(dir, it.Arquivo)
	f.por(it.Nome, it.ID, it.Tamanho, func(ctx context.Context, t *Tarefa) error {
		if _, err := os.Stat(dest); err == nil {
			return nil
		}
		if err := f.cabe(it.Tamanho - tamanho(dest+".parcial")); err != nil {
			return err
		}
		if err := f.baixar(ctx, t, it.URL, dest, shaRemoto(ctx, it)); err != nil {
			return err
		}
		if it.Tipo == "zim" {
			f.mudar(func() { f.religar = true })
		}
		return nil
	})
}

var reSHA = regexp.MustCompile(`\b[0-9a-fA-F]{64}\b`)

// shaRemoto busca a soma publicada pelo servidor; sem ela o download segue
// conferido só pelo tamanho.
func shaRemoto(ctx context.Context, it Item) string {
	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	if it.Tipo == "zim" {
		b, err := pegar(ctx, it.URL+".sha256", 4096)
		if err != nil {
			return ""
		}
		return reSHA.FindString(string(b))
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodHead, it.URL, nil)
	if err != nil {
		return ""
	}
	c := &http.Client{Transport: cliente.Transport, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	r, err := c.Do(req)
	if err != nil {
		return ""
	}
	r.Body.Close()
	return reSHA.FindString(r.Header.Get("X-Linked-Etag"))
}
