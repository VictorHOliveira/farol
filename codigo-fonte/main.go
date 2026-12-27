// Farol: conhecimento offline que roda direto do pendrive.
// Só usa a biblioteca padrão do Go, para poder ser recompilado sem internet.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strings"
	"sync"
	"syscall"
	"time"
)

const versao = "0.4.0"

type Config struct {
	Rede   bool   `json:"rede"`            // aceita acessos de outros aparelhos do Wi-Fi
	Modelo string `json:"modelo"`          // arquivo .gguf preferido
	Senha  string `json:"senha,omitempty"` // embaralhada, para acesso pelo Wi-Fi
}

type App struct {
	base    string // pasta do pendrive
	mu      sync.Mutex
	cfg     Config
	porta   int
	kiwix   *Processo
	llama   *Processo
	fila    *Fila
	guias   *Guias
	cat     *Catalogo
	pontoMu sync.Mutex
	porta1  Portaria
	// encerrar fecha tudo em ordem; com true, abre de novo em seguida
	encerrar func(reiniciar bool)
}

func (a *App) caminho(p ...string) string {
	return filepath.Join(append([]string{a.base}, p...)...)
}

func plataforma() string { return runtime.GOOS + "-" + runtime.GOARCH }

func acharBase(dada string) (string, error) {
	cands := []string{dada}
	if dada == "" {
		exe, err := os.Executable()
		if err != nil {
			return "", err
		}
		if r, err := filepath.EvalSymlinks(exe); err == nil {
			exe = r
		}
		d := filepath.Dir(exe)
		cands = []string{d, filepath.Dir(d)}
	}
	for _, c := range cands {
		if _, err := os.Stat(filepath.Join(c, "sistema", "web", "index.html")); err == nil {
			return filepath.Abs(c)
		}
	}
	return "", errors.New("não encontrei a pasta \"sistema\" ao lado do programa. Extraia o arquivo .zip inteiro para o pendrive antes de abrir")
}

func novoApp(base string) (*App, error) {
	a := &App{base: base}
	for _, d := range []string{"biblioteca", "mapas", "modelos-ia", "documentos", "guias", "dados/motores", "dados/logs"} {
		if err := os.MkdirAll(a.caminho(filepath.FromSlash(d)), 0o755); err != nil {
			return nil, fmt.Errorf("não consigo gravar no pendrive: %w", err)
		}
	}
	if b, err := os.ReadFile(a.caminho("dados", "config.json")); err == nil {
		_ = json.Unmarshal(b, &a.cfg)
	}
	a.encerrar = func(bool) {}
	a.porta1.passes = map[string]time.Time{}
	a.kiwix = &Processo{nome: "kiwix"}
	a.llama = &Processo{nome: "ia"}
	a.guias = &Guias{dir: a.caminho("guias")}
	a.cat = &Catalogo{app: a}
	a.fila = novaFila(a)
	return a, nil
}

func (a *App) salvarConfig() error {
	a.mu.Lock()
	b, _ := json.MarshalIndent(a.cfg, "", "  ")
	a.mu.Unlock()
	return gravarSeguro(a.caminho("dados", "config.json"), b)
}

// gravarSeguro escreve num temporário e renomeia, para uma retirada
// brusca do pendrive não deixar um arquivo pela metade.
func gravarSeguro(dest string, b []byte) error {
	tmp := dest + ".tmp"
	f, err := os.Create(tmp)
	if err != nil {
		return err
	}
	_, err = f.Write(b)
	if err == nil {
		err = f.Sync()
	}
	if e := f.Close(); err == nil {
		err = e
	}
	if err != nil {
		return err
	}
	return os.Rename(tmp, dest)
}

func endereco(rede bool) string {
	if rede {
		return "0.0.0.0"
	}
	return "127.0.0.1"
}

func portaLivre(host string, preferida int) (net.Listener, int, error) {
	var ult error
	for p := preferida; p < preferida+40; p++ {
		l, err := net.Listen("tcp4", fmt.Sprintf("%s:%d", host, p))
		if err == nil {
			return l, p, nil
		}
		ult = err
	}
	return nil, 0, ult
}

var redeVirtual = regexp.MustCompile(`(?i)vethernet|wsl|docker|virtualbox|vmware|hyper-v|^br-|^veth|^virbr`)

func ipsLocais() []string {
	var r []string
	ifs, _ := net.Interfaces()
	for _, i := range ifs {
		if i.Flags&net.FlagUp == 0 || redeVirtual.MatchString(i.Name) {
			continue // o celular não alcança redes de máquinas virtuais
		}
		ads, _ := i.Addrs()
		for _, x := range ads {
			if n, ok := x.(*net.IPNet); ok && n.IP.To4() != nil && n.IP.IsPrivate() {
				r = append(r, n.IP.String())
			}
		}
	}
	return r
}

// jaAberto procura outro Farol desta mesma pasta e devolve a porta dele.
func jaAberto(base string, porta int) int {
	cli := http.Client{Timeout: 400 * time.Millisecond, Transport: &http.Transport{Proxy: nil}}
	achou := make(chan int, 4)
	for i := 0; i < 4; i++ {
		go func(p int) {
			r, err := cli.Get(fmt.Sprintf("http://127.0.0.1:%d/api/vivo", p))
			if err == nil {
				defer r.Body.Close()
				var v struct{ Base string }
				if json.NewDecoder(io.LimitReader(r.Body, 4096)).Decode(&v) == nil && v.Base == base {
					achou <- p
					return
				}
			}
			achou <- 0
		}(porta + i)
	}
	r := 0
	for i := 0; i < 4; i++ {
		if p := <-achou; p != 0 {
			r = p
		}
	}
	return r
}

func abrirNavegador(u string) {
	var c *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		c = exec.Command("rundll32", "url.dll,FileProtocolHandler", u)
	case "darwin":
		c = exec.Command("open", u)
	default:
		c = exec.Command("xdg-open", u)
	}
	_ = c.Start()
}

func main() {
	base := flag.String("base", "", "pasta do Farol (padrão: onde o programa está)")
	semNav := flag.Bool("sem-navegador", false, "não abrir o navegador")
	reinicio := flag.Bool("reinicio", false, "uso interno")
	porta := flag.Int("porta", 8420, "porta preferida")
	flag.Parse()

	falhar := func(err error) {
		fmt.Println("\n  ERRO:", err)
		avisarErro(err.Error())
		os.Exit(1)
	}
	b, err := acharBase(*base)
	if err != nil {
		falhar(err)
	}
	if *reinicio { // espera a versão anterior sair
		for i := 0; i < 60 && jaAberto(b, *porta) != 0; i++ {
			time.Sleep(200 * time.Millisecond)
		}
	} else if p := jaAberto(b, *porta); p != 0 { // clicou duas vezes: só mostra
		fmt.Println("  O Farol já está aberto.")
		if !*semNav {
			abrirNavegador(fmt.Sprintf("http://localhost:%d", p))
			time.Sleep(time.Second)
		}
		return
	}
	a, err := novoApp(b)
	if err != nil {
		falhar(err)
	}
	host := endereco(a.cfg.Rede)
	l, p, err := portaLivre(host, *porta)
	if err != nil {
		falhar(err)
	}
	a.porta = p
	link := fmt.Sprintf("http://localhost:%d", p)
	fmt.Printf("\n  FAROL %s\n\n  Aberto em: %s\n", versao, link)
	if a.cfg.Rede {
		for _, ip := range ipsLocais() {
			fmt.Printf("  No celular (mesmo Wi-Fi): http://%s:%d\n", ip, p)
		}
	}
	fmt.Print("\n  Deixe esta janela aberta enquanto usa.\n  Para sair: no Farol, Mais > Encerrar (ou Ctrl+C aqui). Só depois retire o pendrive.\n\n")

	srv := &http.Server{Handler: a.rotas(), ReadHeaderTimeout: 10 * time.Second}
	go a.ligarKiwix()
	if !*semNav {
		go func() { time.Sleep(400 * time.Millisecond); abrirNavegador(link) }()
	}
	tirarIcone := mostrarIcone(func() { abrirNavegador(link) }, func() { a.encerrar(false) })
	var umaVez sync.Once
	a.encerrar = func(reiniciar bool) {
		umaVez.Do(func() {
			fmt.Println("  Encerrando...")
			tirarIcone()
			a.fila.pararTudo()
			a.kiwix.parar()
			a.llama.parar()
			ctx, c := context.WithTimeout(context.Background(), 2*time.Second)
			_ = srv.Shutdown(ctx)
			c()
			_ = srv.Close()
			if reiniciar {
				if exe, err := os.Executable(); err == nil {
					n := exec.Command(exe, "--base", a.base, "--porta", fmt.Sprint(*porta), "--sem-navegador", "--reinicio")
					n.Stdout, n.Stderr = os.Stdout, os.Stderr
					_ = n.Start()
				}
			}
			os.Exit(0)
		})
	}
	sinal := make(chan os.Signal, 1)
	signal.Notify(sinal, os.Interrupt, syscall.SIGTERM)
	go func() { <-sinal; a.encerrar(false) }()
	if err := srv.Serve(l); err != nil && err != http.ErrServerClosed {
		falhar(err)
	}
	select {}
}

// ---------- HTTP ----------

// O registro do Windows às vezes associa .js a text/plain, então os tipos
// são definidos aqui em vez de confiar no sistema.
var mimes = map[string]string{
	".html": "text/html; charset=utf-8", ".css": "text/css; charset=utf-8",
	".js": "text/javascript; charset=utf-8", ".mjs": "text/javascript; charset=utf-8",
	".json": "application/json", ".geojson": "application/json", ".svg": "image/svg+xml",
	".png": "image/png", ".jpg": "image/jpeg", ".jpeg": "image/jpeg", ".webp": "image/webp",
	".gif": "image/gif", ".woff2": "font/woff2", ".pbf": "application/x-protobuf",
	".pmtiles": "application/octet-stream", ".pdf": "application/pdf",
	".txt": "text/plain; charset=utf-8", ".md": "text/plain; charset=utf-8",
	".epub": "application/epub+zip", ".mp4": "video/mp4", ".mp3": "audio/mpeg",
}

func arquivos(dir, prefixo string) http.Handler {
	fs := http.FileServer(http.Dir(dir))
	return http.StripPrefix(prefixo, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if m, ok := mimes[strings.ToLower(filepath.Ext(r.URL.Path))]; ok {
			w.Header().Set("Content-Type", m)
		}
		w.Header().Set("Cache-Control", "no-cache") // sempre confere se mudou
		fs.ServeHTTP(w, r)
	}))
}

func ehLocal(r *http.Request) bool {
	h, _, _ := net.SplitHostPort(r.RemoteAddr)
	ip := net.ParseIP(h)
	return ip != nil && ip.IsLoopback()
}

// hostValido barra "DNS rebinding": só localhost ou um IP servem de endereço.
func hostValido(r *http.Request) bool {
	h := r.Host
	if x, _, err := net.SplitHostPort(h); err == nil {
		h = x
	}
	return h == "localhost" || net.ParseIP(strings.Trim(h, "[]")) != nil
}

func responder(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	_ = json.NewEncoder(w).Encode(v)
}

func erroHTTP(w http.ResponseWriter, cod int, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(cod)
	_ = json.NewEncoder(w).Encode(map[string]string{"erro": msg})
}

func (a *App) rotas() http.Handler {
	m := http.NewServeMux()
	m.Handle("/", arquivos(a.caminho("sistema", "web"), ""))
	m.Handle("/arquivo/mapas/", arquivos(a.caminho("mapas"), "/arquivo/mapas"))
	docs := arquivos(a.caminho("documentos"), "/arquivo/documentos")
	m.HandleFunc("/arquivo/documentos/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		if strings.ToLower(filepath.Ext(r.URL.Path)) != ".pdf" {
			w.Header().Set("Content-Security-Policy", "sandbox") // HTML alheio não acessa o Farol
		}
		docs.ServeHTTP(w, r)
	})

	ler := func(p string, f http.HandlerFunc) {
		m.HandleFunc(p, func(w http.ResponseWriter, r *http.Request) {
			if r.Method != http.MethodGet {
				erroHTTP(w, 405, "método inválido")
				return
			}
			f(w, r)
		})
	}
	// mudar exige o cabeçalho X-Farol (outro site não consegue enviá-lo) e,
	// quando soDono, que o pedido venha do próprio computador.
	mudar := func(p string, soDono bool, f http.HandlerFunc) {
		m.HandleFunc(p, func(w http.ResponseWriter, r *http.Request) {
			switch {
			case r.Method != http.MethodPost:
				erroHTTP(w, 405, "método inválido")
			case r.Header.Get("X-Farol") != "1":
				erroHTTP(w, 403, "pedido recusado")
			case soDono && !ehLocal(r):
				erroHTTP(w, 403, "Só dá para fazer isso no computador onde o pendrive está.")
			default:
				r.Body = http.MaxBytesReader(w, r.Body, 4<<20)
				f(w, r)
			}
		})
	}

	ler("/api/estado", func(w http.ResponseWriter, r *http.Request) { responder(w, a.estado(r)) })
	ler("/api/guias", func(w http.ResponseWriter, r *http.Request) { responder(w, a.guias.lista()) })
	ler("/api/guia", func(w http.ResponseWriter, r *http.Request) {
		g := a.guias.achar(r.URL.Query().Get("id"))
		if g == nil {
			erroHTTP(w, 404, "Guia não encontrado.")
			return
		}
		responder(w, g)
	})
	ler("/api/busca", a.apiBusca)
	ler("/api/livros", func(w http.ResponseWriter, r *http.Request) { responder(w, a.livros(r.Context())) })
	ler("/api/catalogo", func(w http.ResponseWriter, r *http.Request) {
		c, err := a.cat.obter(r.Context(), r.URL.Query().Get("atualizar") == "1")
		resp := map[string]any{"itens": c.itens, "quando": c.quando}
		if err != nil {
			resp["erro"] = err.Error()
		}
		responder(w, resp)
	})
	ler("/api/downloads", func(w http.ResponseWriter, r *http.Request) { responder(w, a.fila.lista()) })
	mudar("/api/baixar", true, a.apiBaixar)
	mudar("/api/cancelar", true, func(w http.ResponseWriter, r *http.Request) {
		var q struct{ ID int }
		if json.NewDecoder(r.Body).Decode(&q) != nil {
			erroHTTP(w, 400, "pedido inválido")
			return
		}
		a.fila.cancelar(q.ID)
		responder(w, true)
	})
	mudar("/api/config", true, func(w http.ResponseWriter, r *http.Request) {
		var n struct {
			Rede   *bool
			Modelo *string
		}
		if json.NewDecoder(r.Body).Decode(&n) != nil {
			erroHTTP(w, 400, "pedido inválido")
			return
		}
		a.mu.Lock()
		trocou := n.Modelo != nil && *n.Modelo != a.cfg.Modelo
		if trocou {
			a.cfg.Modelo = *n.Modelo
		}
		if n.Rede != nil {
			a.cfg.Rede = *n.Rede
		}
		a.mu.Unlock()
		if err := a.salvarConfig(); err != nil {
			erroHTTP(w, 500, err.Error())
			return
		}
		if trocou {
			a.llama.parar()
		}
		responder(w, true)
	})
	ler("/api/vivo", func(w http.ResponseWriter, r *http.Request) {
		if !ehLocal(r) {
			erroHTTP(w, 403, "só neste computador")
			return
		}
		responder(w, map[string]string{"base": a.base})
	})
	mudar("/api/encerrar", true, func(w http.ResponseWriter, r *http.Request) {
		var q struct{ Reiniciar bool }
		_ = json.NewDecoder(r.Body).Decode(&q)
		responder(w, true)
		go func() { time.Sleep(300 * time.Millisecond); a.encerrar(q.Reiniciar) }()
	})
	mudar("/api/entrar", false, a.apiEntrar)
	mudar("/api/senha", true, a.apiSenha)
	ler("/api/ficha", a.apiFicha)
	mudar("/api/ficha/salvar", false, a.apiFichaSalvar)
	ler("/api/mural", a.apiMural)
	mudar("/api/mural/mudar", false, a.apiMuralMudar)
	ler("/api/pendrive", a.apiPendrive)
	mudar("/api/conferir", true, func(w http.ResponseWriter, r *http.Request) { a.fila.porConferencia(); responder(w, true) })
	mudar("/api/copiar", true, a.apiCopiar)
	mudar("/api/recarregar", true, func(w http.ResponseWriter, r *http.Request) {
		go a.ligarKiwix()
		responder(w, true)
	})
	mudar("/api/ia/ligar", false, func(w http.ResponseWriter, r *http.Request) {
		if err := a.ligarIA(); err != nil {
			erroHTTP(w, 500, err.Error())
			return
		}
		responder(w, true)
	})
	mudar("/api/ia/desligar", true, func(w http.ResponseWriter, r *http.Request) { a.llama.parar(); responder(w, true) })
	mudar("/api/chat", false, a.apiChat)
	ler("/api/pontos", func(w http.ResponseWriter, r *http.Request) {
		a.pontoMu.Lock()
		defer a.pontoMu.Unlock()
		b, err := os.ReadFile(a.caminho("dados", "pontos.json"))
		if err != nil || !json.Valid(b) {
			b = []byte("[]")
		}
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "no-store")
		_, _ = w.Write(b)
	})
	mudar("/api/pontos/salvar", false, func(w http.ResponseWriter, r *http.Request) {
		var p []struct {
			ID   string  `json:"id"`
			Nome string  `json:"nome"`
			Lat  float64 `json:"lat"`
			Lon  float64 `json:"lon"`
		}
		b, err := io.ReadAll(r.Body)
		if err != nil || json.Unmarshal(b, &p) != nil {
			erroHTTP(w, 400, "pontos inválidos")
			return
		}
		b, _ = json.MarshalIndent(p, "", "  ")
		a.pontoMu.Lock()
		defer a.pontoMu.Unlock()
		if err := gravarSeguro(a.caminho("dados", "pontos.json"), b); err != nil {
			erroHTTP(w, 500, err.Error())
			return
		}
		responder(w, true)
	})

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !hostValido(r) {
			http.Error(w, "endereço inválido", http.StatusForbidden)
			return
		}
		w.Header().Set("Referrer-Policy", "no-referrer")
		if !a.liberado(r) {
			erroHTTP(w, 401, "Este Farol pede uma senha.")
			return
		}
		m.ServeHTTP(w, r)
	})
}

type Arquivo struct {
	Nome    string `json:"nome"`
	Tamanho int64  `json:"tamanho"`
	URL     string `json:"url,omitempty"`
}

func listar(dir, prefixo string, exts ...string) []Arquivo {
	r := []Arquivo{}
	_ = filepath.WalkDir(dir, func(p string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() || strings.HasPrefix(d.Name(), ".") {
			return nil
		}
		ok := len(exts) == 0
		for _, e := range exts {
			ok = ok || strings.EqualFold(filepath.Ext(p), e)
		}
		if !ok {
			return nil
		}
		rel, _ := filepath.Rel(dir, p)
		rel = filepath.ToSlash(rel)
		x := Arquivo{Nome: rel}
		if i, err := d.Info(); err == nil {
			x.Tamanho = i.Size()
		}
		if prefixo != "" {
			x.URL = prefixo + (&url.URL{Path: rel}).EscapedPath()
		}
		r = append(r, x)
		return nil
	})
	sort.Slice(r, func(i, j int) bool { return strings.ToLower(r[i].Nome) < strings.ToLower(r[j].Nome) })
	return r
}

func (a *App) estado(r *http.Request) map[string]any {
	a.mu.Lock()
	cfg := a.cfg
	a.mu.Unlock()
	livre, total := espacoDisco(a.base)
	docs := []Arquivo{}
	for _, d := range listar(a.caminho("documentos"), "/arquivo/documentos/") {
		if d.Nome != "LEIA-ME.txt" {
			docs = append(docs, d)
		}
	}
	mot := map[string]bool{}
	for _, m := range []string{"kiwix", "llama"} {
		for _, p := range plataformas {
			mot[m+":"+p.id] = a.acharMotor(m, p.id) != ""
		}
	}
	ips := []string{}
	if cfg.Rede {
		for _, ip := range ipsLocais() {
			ips = append(ips, fmt.Sprintf("http://%s:%d", ip, a.porta))
		}
	}
	return map[string]any{
		"versao": versao, "plataforma": plataforma(), "plataformas": plataformas, "local": ehLocal(r),
		"config": map[string]any{"rede": cfg.Rede, "modelo": cfg.Modelo, "senha": cfg.Senha != ""}, "enderecos": ips,
		"disco":   map[string]any{"livre": livre, "total": total, "fat32": ehFAT32(a.base)},
		"ram":     memoriaTotal(),
		"zims":    listar(a.caminho("biblioteca"), "", ".zim"),
		"mapas":   listar(a.caminho("mapas"), "/arquivo/mapas/", ".pmtiles"),
		"modelos": a.modelos(), "documentos": docs, "motores": mot,
		"kiwix": a.kiwix.resumo(), "ia": a.llama.resumo(),
	}
}
