package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type Soma struct {
	Sha string `json:"sha"`
	Tam int64  `json:"tam"`
	Mod int64  `json:"mod"`
}

type Conferencia struct {
	Quando      time.Time `json:"quando"`
	Arquivos    int       `json:"arquivos"`
	Confirmados int       `json:"confirmados"` // iguais à soma publicada pelo servidor
	Novos       int       `json:"novos"`       // primeira conferência: sem com o que comparar
	Ruins       []string  `json:"ruins"`
}

type doDisco struct {
	rel string
	inf os.FileInfo
}

func passageiro(rel string) bool {
	n := strings.ToLower(rel)
	return strings.HasSuffix(n, ".parcial") || strings.HasSuffix(n, ".tmp") || strings.HasPrefix(n, "dados/logs/")
}

func (a *App) tudo() ([]doDisco, int64, error) {
	var r []doDisco
	var t int64
	err := filepath.WalkDir(a.base, func(p string, d os.DirEntry, err error) error {
		rel, _ := filepath.Rel(a.base, p)
		rel = filepath.ToSlash(rel)
		if d != nil && d.IsDir() && (rel == "System Volume Information" || strings.HasPrefix(d.Name(), "$") || (rel != "." && strings.HasPrefix(d.Name(), "."))) {
			return filepath.SkipDir
		}
		if err != nil {
			return err
		}
		if !d.Type().IsRegular() || passageiro(rel) {
			return nil
		}
		i, err := d.Info()
		if err != nil {
			return err
		}
		r = append(r, doDisco{rel, i})
		t += i.Size()
		return nil
	})
	return r, t, err
}

func (a *App) somas() map[string]Soma {
	m := map[string]Soma{}
	if b, err := os.ReadFile(a.caminho("dados", "somas.json")); err == nil {
		_ = json.Unmarshal(b, &m)
	}
	return m
}

func (a *App) salvarSomas(m map[string]Soma) error {
	b, _ := json.Marshal(m)
	return gravarSeguro(a.caminho("dados", "somas.json"), b)
}

// imutavel: estes arquivos nunca mudam depois de baixados, então qualquer
// diferença é defeito, e não edição.
func imutavel(rel string) bool {
	for _, e := range []string{".zim", ".gguf", ".pmtiles"} {
		if strings.HasSuffix(strings.ToLower(rel), e) {
			return true
		}
	}
	return false
}

func (f *Fila) porConferencia() {
	a := f.app
	f.por("Conferir o pendrive", "conferir", 0, func(ctx context.Context, t *Tarefa) error {
		fs, total, err := a.tudo()
		if err != nil {
			return err
		}
		f.mudar(func() { t.Total, t.Nota = total, "lendo cada arquivo" })
		ant, novo := a.somas(), map[string]Soma{}
		c := Conferencia{Ruins: []string{}}
		inicio, lido := time.Now(), int64(0)
		for _, x := range fs {
			if strings.HasPrefix(x.rel, "dados/") && !strings.HasPrefix(x.rel, "dados/motores/") {
				lido += x.inf.Size()
				continue // mudam o tempo todo
			}
			h, err := f.lerSoma(ctx, t, a.caminho(filepath.FromSlash(x.rel)), &lido, inicio)
			if ctx.Err() != nil {
				return ctx.Err()
			}
			c.Arquivos++
			if err != nil {
				c.Ruins = append(c.Ruins, x.rel+" (não abre: "+err.Error()+")")
				continue
			}
			s := Soma{h, x.inf.Size(), x.inf.ModTime().Unix()}
			v, tinha := ant[x.rel]
			ruim := tinha && v.Sha != h && (imutavel(x.rel) || (v.Mod == s.Mod && v.Tam == s.Tam))
			if !ruim && imutavel(x.rel) {
				if o := a.somaOficial(ctx, x.rel); o != "" {
					if strings.EqualFold(o, h) {
						c.Confirmados++
					} else {
						ruim = true
					}
				}
			}
			if ruim {
				c.Ruins = append(c.Ruins, x.rel)
				if tinha {
					novo[x.rel] = v
				}
				continue
			}
			if !tinha {
				c.Novos++
			}
			novo[x.rel] = s
		}
		c.Quando = time.Now()
		if err := a.salvarSomas(novo); err != nil {
			return err
		}
		b, _ := json.Marshal(c)
		if err := gravarSeguro(a.caminho("dados", "conferencia.json"), b); err != nil {
			return err
		}
		f.mudar(func() { t.Nota = "" })
		if len(c.Ruins) > 0 {
			return fmt.Errorf("%d arquivo(s) com defeito. Veja a lista em Mais, Pendrive", len(c.Ruins))
		}
		return nil
	})
}

func (a *App) somaOficial(ctx context.Context, rel string) string {
	d, n, _ := strings.Cut(rel, "/")
	id := "zim:" + n
	if d == "modelos-ia" {
		for _, m := range itensIA() {
			if m.Arquivo == n {
				return shaRemoto(ctx, m)
			}
		}
		return ""
	}
	if d != "biblioteca" {
		return ""
	}
	a.cat.mu.Lock()
	its := a.cat.itens
	a.cat.mu.Unlock()
	for _, i := range its {
		if i.ID == id {
			return shaRemoto(ctx, i)
		}
	}
	return ""
}

func (f *Fila) andar(t *Tarefa, feito int64, inicio time.Time) {
	f.mudar(func() {
		t.Baixado = feito
		if s := time.Since(inicio).Seconds(); s > 1 {
			t.Vel = float64(feito) / s
		}
	})
}

func (f *Fila) lerSoma(ctx context.Context, t *Tarefa, p string, lido *int64, inicio time.Time) (string, error) {
	x, err := os.Open(p)
	if err != nil {
		return "", err
	}
	defer x.Close()
	h := sha256.New()
	buf := make([]byte, 1<<20)
	for {
		if ctx.Err() != nil {
			return "", ctx.Err()
		}
		n, e := x.Read(buf)
		h.Write(buf[:n])
		*lido += int64(n)
		f.andar(t, *lido, inicio)
		if e == io.EOF {
			return hex.EncodeToString(h.Sum(nil)), nil
		}
		if e != nil {
			return "", e
		}
	}
}

// ---------- segunda cópia ----------

type Destino struct {
	Caminho string `json:"caminho"`
	Livre   int64  `json:"livre"`
	Total   int64  `json:"total"`
	Fat32   bool   `json:"fat32"`
	Tem     bool   `json:"tem"` // já existe uma cópia lá
}

func mesmoDisco(a, b string) bool {
	x, y := filepath.VolumeName(a), filepath.VolumeName(b)
	if x != "" || y != "" {
		return strings.EqualFold(x, y)
	}
	r, err := filepath.Rel(b, a)
	return err == nil && r != ".." && !strings.HasPrefix(r, "../")
}

func (a *App) destinos() []Destino {
	r := []Destino{}
	for _, d := range discos() {
		if mesmoDisco(a.base, d) {
			continue
		}
		l, t := espacoDisco(d)
		if t == 0 {
			continue
		}
		_, err := os.Stat(filepath.Join(d, "Farol", "sistema", "web", "index.html"))
		r = append(r, Destino{d, l, t, ehFAT32(d), err == nil})
	}
	return r
}

func (a *App) apiCopiar(w http.ResponseWriter, r *http.Request) {
	var q struct{ Destino string }
	if json.NewDecoder(r.Body).Decode(&q) != nil {
		erroHTTP(w, 400, "pedido inválido")
		return
	}
	for _, d := range a.destinos() {
		if d.Caminho == q.Destino {
			a.fila.porCopia(filepath.Join(d.Caminho, "Farol"), d)
			responder(w, true)
			return
		}
	}
	erroHTTP(w, 400, "Esse disco não está mais conectado.")
}

func (f *Fila) porCopia(dest string, d Destino) {
	f.por("Copiar o Farol para "+d.Caminho, "copiar:"+dest, 0, func(ctx context.Context, t *Tarefa) error {
		n, err := f.copiar(ctx, t, dest, d)
		if err == nil && n > 0 {
			f.mudar(func() { t.Nota = fmt.Sprintf("pronto; %d arquivo(s) mais novos no destino foram mantidos", n) })
		}
		return err
	})
}

// copiar só acrescenta e atualiza: nunca apaga nada no destino, e não
// sobrescreve um arquivo que lá esteja mais novo.
func (f *Fila) copiar(ctx context.Context, t *Tarefa, dest string, d Destino) (int, error) {
	a := f.app
	fs, _, err := a.tudo()
	if err != nil {
		return 0, err
	}
	var falta []doDisco
	var total int64
	mantidos := 0
	for _, x := range fs {
		i, err := os.Stat(filepath.Join(dest, filepath.FromSlash(x.rel)))
		if err == nil {
			dif := x.inf.ModTime().Unix() - i.ModTime().Unix()
			if i.Size() == x.inf.Size() && dif >= -3 && dif <= 3 {
				continue
			}
			if dif < -3 {
				mantidos++
				continue
			}
		}
		if d.Fat32 && x.inf.Size() > max4G {
			return 0, errors.New("O disco de destino está em FAT32, que não aceita arquivos acima de 4 GB. Reformate em exFAT.")
		}
		falta = append(falta, x)
		total += x.inf.Size()
	}
	if livre, _ := espacoDisco(d.Caminho); total+64<<20 > livre {
		return 0, fmt.Errorf("Falta espaço no destino: precisa de %.1f GB e há %.1f GB livres.", float64(total)/1e9, float64(livre)/1e9)
	}
	f.mudar(func() { t.Total, t.Nota = total, "copiando" })
	inicio, feito := time.Now(), int64(0)
	buf := make([]byte, 1<<20)
	for _, x := range falta {
		alvo := filepath.Join(dest, filepath.FromSlash(x.rel))
		if err := os.MkdirAll(filepath.Dir(alvo), 0o755); err != nil {
			return 0, err
		}
		err := func() error {
			o, err := os.Open(a.caminho(filepath.FromSlash(x.rel)))
			if err != nil {
				return err
			}
			defer o.Close()
			tmp := alvo + ".parcial"
			n, err := os.OpenFile(tmp, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o755)
			if err != nil {
				return err
			}
			for err == nil {
				if err = ctx.Err(); err != nil {
					break
				}
				k, e := o.Read(buf)
				if k > 0 {
					if _, err = n.Write(buf[:k]); err != nil {
						break
					}
					feito += int64(k)
					f.andar(t, feito, inicio)
				}
				if e == io.EOF {
					err = n.Sync()
					break
				}
				err = e
			}
			if e := n.Close(); err == nil {
				err = e
			}
			if err != nil {
				_ = os.Remove(tmp)
				return err
			}
			_ = os.Chtimes(tmp, time.Now(), x.inf.ModTime())
			return os.Rename(tmp, alvo)
		}()
		if err != nil {
			return 0, err
		}
	}
	f.mudar(func() { t.Nota = "" })
	return mantidos, nil
}

func (a *App) apiPendrive(w http.ResponseWriter, r *http.Request) {
	var c *Conferencia
	if b, err := os.ReadFile(a.caminho("dados", "conferencia.json")); err == nil {
		_ = json.Unmarshal(b, &c)
	}
	responder(w, map[string]any{"conferencia": c, "destinos": a.destinos()})
}
