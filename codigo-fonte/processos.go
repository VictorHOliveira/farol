package main

import (
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"
)

// Processo cuida de um motor externo (kiwix-serve ou llama-server).
type Processo struct {
	nome   string
	ligar  sync.Mutex // um arranque por vez
	mu     sync.Mutex
	cmd    *exec.Cmd
	fim    chan struct{}
	porta  int
	estado string // "", ligando, pronto, erro
	erro   string
	extra  string
}

func (p *Processo) resumo() map[string]any {
	p.mu.Lock()
	defer p.mu.Unlock()
	return map[string]any{"estado": p.estado, "porta": p.porta, "erro": p.erro, "modelo": p.extra}
}

func (p *Processo) pronto() (int, bool) {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.porta, p.estado == "pronto"
}

func (p *Processo) parar() {
	p.mu.Lock()
	c, fim := p.cmd, p.fim
	p.cmd = nil
	p.estado, p.erro = "", ""
	p.mu.Unlock()
	if c != nil && c.Process != nil {
		_ = c.Process.Kill()
		select {
		case <-fim:
		case <-time.After(3 * time.Second):
		}
	}
}

func (p *Processo) falhou(msg string) error {
	p.mu.Lock()
	p.estado, p.erro = "erro", msg
	p.mu.Unlock()
	return errors.New(msg)
}

// iniciar roda o programa e espera a URL de teste responder 200.
func (p *Processo) iniciar(exe, log string, args []string, porta int, teste string, limite time.Duration) error {
	p.parar()
	f, err := os.Create(log)
	if err != nil {
		return p.falhou(err.Error())
	}
	_ = os.Chmod(exe, 0o755)
	c := exec.Command(exe, args...)
	c.Dir = filepath.Dir(exe)
	c.Stdout, c.Stderr = f, f
	c.Env = os.Environ()
	if runtime.GOOS == "linux" {
		c.Env = append(c.Env, "LD_LIBRARY_PATH="+filepath.Dir(exe))
	}
	semJanela(c)
	if err := c.Start(); err != nil {
		f.Close()
		return p.falhou("não consegui iniciar " + filepath.Base(exe) + ": " + err.Error())
	}
	prenderFilho(c.Process.Pid)
	fim := make(chan struct{})
	p.mu.Lock()
	p.cmd, p.fim, p.porta, p.estado, p.erro = c, fim, porta, "ligando", ""
	p.mu.Unlock()
	go func() {
		_ = c.Wait()
		f.Close()
		close(fim)
		p.mu.Lock()
		if p.cmd == c { // morreu sozinho
			p.cmd = nil
			p.estado, p.erro = "erro", dicaDoLog(log)
		}
		p.mu.Unlock()
	}()
	cli := http.Client{Timeout: 3 * time.Second}
	ate := time.Now().Add(limite)
	for time.Now().Before(ate) {
		select {
		case <-fim:
			return errors.New(dicaDoLog(log))
		case <-time.After(250 * time.Millisecond):
		}
		r, err := cli.Get(teste)
		if err == nil {
			r.Body.Close()
			if r.StatusCode == 200 {
				p.mu.Lock()
				ok := p.cmd == c
				if ok {
					p.estado = "pronto"
				}
				p.mu.Unlock()
				if !ok {
					return errors.New("interrompido")
				}
				return nil
			}
		}
	}
	p.parar()
	return p.falhou("demorou demais para responder")
}

func dicaDoLog(log string) string {
	b, _ := os.ReadFile(log)
	s := strings.TrimSpace(string(b))
	if s == "" {
		if runtime.GOOS == "windows" {
			return "o programa fechou sem mensagem. Neste Windows pode faltar o \"Microsoft Visual C++ Redistributable\" (x64)"
		}
		return "o programa fechou sem mensagem"
	}
	l := strings.Split(s, "\n")
	if len(l) > 4 {
		l = l[len(l)-4:]
	}
	s = strings.Join(l, " | ")
	if len(s) > 500 {
		s = s[len(s)-500:]
	}
	return "o programa fechou: " + s
}

func (a *App) ligarKiwix() {
	p := a.kiwix
	p.ligar.Lock()
	defer p.ligar.Unlock()
	exe := a.acharMotor("kiwix", plataforma())
	var zims []string
	for _, z := range listar(a.caminho("biblioteca"), "", ".zim") {
		zims = append(zims, a.caminho("biblioteca", filepath.FromSlash(z.Nome)))
	}
	if exe == "" || len(zims) == 0 {
		p.parar()
		return
	}
	a.mu.Lock()
	host := endereco(a.cfg.Rede)
	a.mu.Unlock()
	p.parar()
	l, porta, err := portaLivre(host, a.porta+1)
	if err != nil {
		_ = p.falhou(err.Error())
		return
	}
	l.Close()
	args := []string{fmt.Sprintf("--port=%d", porta), "--blockexternal"}
	if host == "127.0.0.1" { // sem endereço ele atende a rede toda; "0.0.0.0" é recusado
		args = append(args, "--address="+host)
	}
	args = append(args, zims...)
	_ = p.iniciar(exe, a.caminho("dados", "logs", "kiwix.log"), args, porta,
		fmt.Sprintf("http://127.0.0.1:%d/catalog/v2/entries?count=1", porta), 5*time.Minute)
}

func (a *App) modelos() []Arquivo {
	r := []Arquivo{}
	for _, m := range listar(a.caminho("modelos-ia"), "", ".gguf") {
		if !strings.Contains(strings.ToLower(m.Nome), "mmproj") {
			r = append(r, m)
		}
	}
	return r
}

// modeloEscolhido usa o preferido ou, sem preferência, o maior que cabe com
// folga na memória deste computador.
func (a *App) modeloEscolhido() string {
	ms := a.modelos()
	a.mu.Lock()
	pref := a.cfg.Modelo
	a.mu.Unlock()
	var melhor, menor *Arquivo
	limite := memoriaTotal() * 45 / 100
	for i := range ms {
		m := &ms[i]
		if m.Nome == pref {
			return pref
		}
		if m.Tamanho <= limite && (melhor == nil || m.Tamanho > melhor.Tamanho) {
			melhor = m
		}
		if menor == nil || m.Tamanho < menor.Tamanho {
			menor = m
		}
	}
	if melhor != nil {
		return melhor.Nome
	}
	if menor != nil {
		return menor.Nome
	}
	return ""
}

func (a *App) ligarIA() error {
	p := a.llama
	p.ligar.Lock()
	defer p.ligar.Unlock()
	if _, ok := p.pronto(); ok {
		return nil
	}
	exe := a.acharMotor("llama", plataforma())
	if exe == "" {
		return errors.New("O motor da IA para este sistema ainda não foi baixado.")
	}
	mod := a.modeloEscolhido()
	if mod == "" {
		return errors.New("Nenhum modelo de IA no pendrive ainda.")
	}
	l, porta, err := portaLivre("127.0.0.1", a.porta+50)
	if err != nil {
		return err
	}
	l.Close()
	p.mu.Lock()
	p.extra = mod
	p.mu.Unlock()
	args := []string{"-m", a.caminho("modelos-ia", filepath.FromSlash(mod)),
		"--host", "127.0.0.1", "--port", fmt.Sprint(porta), "-c", "8192", "-np", "1"}
	return p.iniciar(exe, a.caminho("dados", "logs", "ia.log"), args, porta,
		fmt.Sprintf("http://127.0.0.1:%d/health", porta), 6*time.Minute)
}
