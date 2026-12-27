package main

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"
	"unicode/utf8"
)

// ---------- senha do Wi-Fi ----------

type Portaria struct {
	mu     sync.Mutex
	passes map[string]time.Time
	erros  int
	trava  time.Time
}

func aleatorio(n int) string {
	b := make([]byte, n)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

func embaralhar(sal, senha string) string {
	h := sha256.Sum256([]byte(sal + ":" + senha))
	for i := 0; i < 200000; i++ {
		h = sha256.Sum256(append(h[:], sal...))
	}
	return sal + ":" + hex.EncodeToString(h[:])
}

func senhaConfere(guardada, dada string) bool {
	sal, _, ok := strings.Cut(guardada, ":")
	return ok && subtle.ConstantTimeCompare([]byte(embaralhar(sal, dada)), []byte(guardada)) == 1
}

func (a *App) temSenha() bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.cfg.Senha != ""
}

func (a *App) entrou(r *http.Request) bool {
	c, err := r.Cookie("farol")
	if err != nil {
		return false
	}
	a.porta1.mu.Lock()
	defer a.porta1.mu.Unlock()
	v, ok := a.porta1.passes[c.Value]
	return ok && time.Now().Before(v)
}

// liberado: o próprio computador sempre passa; os outros precisam da senha,
// se houver. Guias e páginas ficam abertos: são para qualquer pessoa em apuros.
func (a *App) liberado(r *http.Request) bool {
	p := r.URL.Path
	if ehLocal(r) || !a.temSenha() || a.entrou(r) {
		return true
	}
	return !(strings.HasPrefix(p, "/api/") || strings.HasPrefix(p, "/arquivo/")) ||
		p == "/api/guias" || p == "/api/guia" || p == "/api/entrar"
}

func (a *App) apiEntrar(w http.ResponseWriter, r *http.Request) {
	var q struct{ Senha string }
	if json.NewDecoder(r.Body).Decode(&q) != nil {
		erroHTTP(w, 400, "pedido inválido")
		return
	}
	a.mu.Lock()
	g := a.cfg.Senha
	a.mu.Unlock()
	pt := &a.porta1
	pt.mu.Lock()
	defer pt.mu.Unlock()
	if time.Now().Before(pt.trava) {
		erroHTTP(w, 429, "Muitas tentativas. Espere um minuto.")
		return
	}
	if g == "" || !senhaConfere(g, q.Senha) {
		if pt.erros++; pt.erros >= 5 {
			pt.erros, pt.trava = 0, time.Now().Add(time.Minute)
		}
		erroHTTP(w, 403, "Senha errada.")
		return
	}
	pt.erros = 0
	t := aleatorio(24)
	pt.passes[t] = time.Now().Add(30 * 24 * time.Hour)
	http.SetCookie(w, &http.Cookie{Name: "farol", Value: t, Path: "/", HttpOnly: true, SameSite: http.SameSiteStrictMode, MaxAge: 30 * 86400})
	responder(w, true)
}

func (a *App) apiSenha(w http.ResponseWriter, r *http.Request) {
	var q struct{ Senha string }
	if json.NewDecoder(r.Body).Decode(&q) != nil {
		erroHTTP(w, 400, "pedido inválido")
		return
	}
	n := ""
	if q.Senha != "" {
		if utf8.RuneCountInString(q.Senha) < 6 {
			erroHTTP(w, 400, "Use pelo menos 6 letras ou números.")
			return
		}
		n = embaralhar(aleatorio(12), q.Senha)
	}
	a.mu.Lock()
	a.cfg.Senha = n
	a.mu.Unlock()
	a.porta1.mu.Lock()
	a.porta1.passes = map[string]time.Time{} // quem estava dentro entra de novo
	a.porta1.mu.Unlock()
	if err := a.salvarConfig(); err != nil {
		erroHTTP(w, 500, err.Error())
		return
	}
	responder(w, true)
}

// ---------- família, kit e mural ----------

type Ficha struct {
	Rev   int             `json:"rev"`
	Dados json.RawMessage `json:"dados"`
}

var fichas = map[string]bool{"familia": true, "kit": true}

func (a *App) lerFicha(x string) Ficha {
	f := Ficha{Dados: json.RawMessage("null")}
	if b, err := os.ReadFile(a.caminho("dados", x+".json")); err == nil {
		_ = json.Unmarshal(b, &f)
	}
	return f
}

// A ficha da família tem dados de saúde: outro aparelho só vê com senha.
func (a *App) podeFicha(w http.ResponseWriter, r *http.Request, x string) bool {
	if !fichas[x] {
		erroHTTP(w, 404, "ficha desconhecida")
		return false
	}
	if x == "familia" && !ehLocal(r) && !a.entrou(r) {
		erroHTTP(w, 403, "A ficha da família só abre em outro aparelho depois que você criar uma senha. No computador, abra Mais e depois Senha do Wi-Fi.")
		return false
	}
	return true
}

func (a *App) apiFicha(w http.ResponseWriter, r *http.Request) {
	x := r.URL.Query().Get("x")
	if a.podeFicha(w, r, x) {
		a.pontoMu.Lock()
		defer a.pontoMu.Unlock()
		responder(w, a.lerFicha(x))
	}
}

func (a *App) apiFichaSalvar(w http.ResponseWriter, r *http.Request) {
	x := r.URL.Query().Get("x")
	if !a.podeFicha(w, r, x) {
		return
	}
	var n Ficha
	b, err := io.ReadAll(r.Body)
	if err != nil || json.Unmarshal(b, &n) != nil || len(n.Dados) == 0 {
		erroHTTP(w, 400, "dados inválidos")
		return
	}
	a.pontoMu.Lock()
	defer a.pontoMu.Unlock()
	if at := a.lerFicha(x); at.Rev != n.Rev {
		erroHTTP(w, 409, "Outro aparelho mudou esta página antes de você. Recarregue e refaça a mudança.")
		return
	}
	n.Rev++
	b, _ = json.MarshalIndent(n, "", " ")
	if err := gravarSeguro(a.caminho("dados", x+".json"), b); err != nil {
		erroHTTP(w, 500, err.Error())
		return
	}
	responder(w, n.Rev)
}

type Recado struct {
	ID     string    `json:"id"`
	Nome   string    `json:"nome"`
	Texto  string    `json:"texto"`
	Quando time.Time `json:"quando"`
}

func (a *App) recados() []Recado {
	r := []Recado{}
	if b, err := os.ReadFile(a.caminho("dados", "mural.json")); err == nil {
		_ = json.Unmarshal(b, &r)
	}
	return r
}

func (a *App) apiMural(w http.ResponseWriter, r *http.Request) {
	a.pontoMu.Lock()
	defer a.pontoMu.Unlock()
	responder(w, a.recados())
}

func (a *App) apiMuralMudar(w http.ResponseWriter, r *http.Request) {
	var q struct{ Nome, Texto, Apagar string }
	if json.NewDecoder(r.Body).Decode(&q) != nil {
		erroHTTP(w, 400, "pedido inválido")
		return
	}
	a.pontoMu.Lock()
	defer a.pontoMu.Unlock()
	rs := a.recados()
	if q.Apagar != "" {
		n := []Recado{}
		for _, x := range rs {
			if x.ID != q.Apagar {
				n = append(n, x)
			}
		}
		rs = n
	} else {
		q.Nome, q.Texto = strings.TrimSpace(q.Nome), strings.TrimSpace(q.Texto)
		if q.Texto == "" || q.Nome == "" || len(q.Texto) > 2000 || len(q.Nome) > 80 {
			erroHTTP(w, 400, "Escreva o nome e um recado de até 2.000 letras.")
			return
		}
		rs = append(rs, Recado{aleatorio(6), q.Nome, q.Texto, time.Now()})
		if len(rs) > 300 {
			rs = rs[len(rs)-300:]
		}
	}
	b, _ := json.MarshalIndent(rs, "", " ")
	if err := gravarSeguro(a.caminho("dados", "mural.json"), b); err != nil {
		erroHTTP(w, 500, err.Error())
		return
	}
	responder(w, rs)
}
