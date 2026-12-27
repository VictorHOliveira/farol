package main

import (
	"context"
	"encoding/json"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path"
	"regexp"
	"strings"
	"sync"
	"time"
)

// Endereços de onde vem o conteúdo. São variáveis só para os testes.
var (
	urlKiwixCatalogo = "https://library.kiwix.org/catalog/v2/entries"
	urlKiwixMotores  = "https://download.kiwix.org/release/kiwix-tools/"
	urlLlama         = "https://api.github.com/repos/ggml-org/llama.cpp/releases?per_page=30"
	urlPmtiles       = "https://api.github.com/repos/protomaps/go-pmtiles/releases?per_page=5"
	urlMapaMundo     = "https://build.protomaps.com/"
	urlModelos       = "https://huggingface.co/unsloth/"
)

type Plataforma struct {
	id      string
	ID      string `json:"id"`
	Nome    string `json:"nome"`
	kiwix   string
	llama   string
	pmtiles string
}

var plataformas = []Plataforma{
	{"windows-amd64", "windows-amd64", "Windows", `win-(?:x86_64|i686)`, `win-cpu-x64\.zip`, `Windows_x86_64`},
	{"darwin-arm64", "darwin-arm64", "Mac (chip M)", `macos-arm64`, `macos-arm64\.tar\.gz`, `Darwin_arm64`},
	{"darwin-amd64", "darwin-amd64", "Mac (Intel)", `macos-x86_64`, `macos-x64\.tar\.gz`, `Darwin_x86_64`},
	{"linux-amd64", "linux-amd64", "Linux", `linux-x86_64`, `ubuntu-x64\.tar\.gz`, `Linux_x86_64`},
}

func acharPlataforma(id string) *Plataforma {
	for i := range plataformas {
		if plataformas[i].id == id {
			return &plataformas[i]
		}
	}
	return nil
}

type Item struct {
	ID        string `json:"id"`
	Tipo      string `json:"tipo"` // zim, ia
	Nome      string `json:"nome"`
	Descricao string `json:"descricao"`
	Idioma    string `json:"idioma"`
	Tamanho   int64  `json:"tamanho"`
	Grupo     string `json:"grupo"` // tema, para os recomendados
	Nota      string `json:"nota,omitempty"`
	Arquivo   string `json:"arquivo"`
	URL       string `json:"url"`
}

// recomendado casa com o nome do arquivo no catálogo do Kiwix. Se um deles
// sair do ar, ele apenas deixa de aparecer.
type recomendado struct{ re, grupo, nome, nota string }

var recomendados = []recomendado{
	{`^wikipedia_pt_all_nopic`, "Conhecimento geral", "Wikipédia completa em português, sem fotos", "Melhor custo-benefício: todos os artigos, bem menor."},
	{`^wikipedia_pt_all_maxi`, "Conhecimento geral", "Wikipédia completa em português, com fotos", ""},
	{`^wikibooks_pt_all_maxi`, "Conhecimento geral", "Wikilivros em português", "Livros didáticos livres."},
	{`^wiktionary_pt_all_maxi`, "Conhecimento geral", "Dicionário em português", ""},
	{`^wikipedia_pt_medicine_maxi`, "Saúde", "Medicina em português", "Artigos médicos da Wikipédia."},
	{`^wikipedia_en_medicine_maxi`, "Saúde", "Medicina em inglês", "Mais completa que a versão em português."},
	{`^zimgit-medicine_en`, "Saúde", "Manuais de medicina de campo", "Em inglês."},
	{`^zimgit-post-disaster_en`, "Sobrevivência", "Manuais pós-desastre", "Em inglês."},
	{`^zimgit-water_en`, "Sobrevivência", "Água: captar, filtrar e tratar", "Em inglês."},
	{`^zimgit-food-preparation_en`, "Sobrevivência", "Preparo e conservação de alimentos", "Em inglês."},
	{`^zimgit-knots_en`, "Sobrevivência", "Nós e amarras", "Em inglês."},
	{`^outdoors\.stackexchange\.com_en_all`, "Sobrevivência", "Perguntas sobre vida ao ar livre", "Em inglês."},
	{`^gardening\.stackexchange\.com_en_all`, "Sobrevivência", "Perguntas sobre cultivo", "Em inglês."},
	{`^ifixit_pt_all`, "Consertar e construir", "iFixit em português", "Conserto de aparelhos, passo a passo."},
	{`^ifixit_en_all`, "Consertar e construir", "iFixit em inglês", "Bem mais guias que em português."},
	{`^electronics\.stackexchange\.com_en_all`, "Consertar e construir", "Perguntas sobre eletrônica", "Em inglês."},
	{`^diy\.stackexchange\.com_en_all`, "Consertar e construir", "Perguntas sobre reparos em casa", "Em inglês."},
	{`^mechanics\.stackexchange\.com_en_all`, "Consertar e construir", "Perguntas sobre mecânica", "Em inglês."},
	{`^ham\.stackexchange\.com_en_all`, "Consertar e construir", "Perguntas sobre radioamadorismo", "Em inglês."},
	{`^arduino\.stackexchange\.com_en_all`, "Consertar e construir", "Perguntas sobre Arduino", "Em inglês."},
}

var modelosIA = []Item{
	{ID: "ia:2b", Nome: "Qwen3.5 2B, leve", Descricao: "Para computadores com 4 a 8 GB de memória. Responde rápido e erra mais.", Tamanho: 1280835840, Arquivo: "Qwen3.5-2B-Q4_K_M.gguf", URL: "Qwen3.5-2B-GGUF/resolve/main/Qwen3.5-2B-Q4_K_M.gguf"},
	{ID: "ia:4b", Nome: "Qwen3.5 4B, equilibrado", Descricao: "Para 8 GB de memória ou mais. O melhor ponto de partida.", Nota: "recomendado", Tamanho: 2740000000, Arquivo: "Qwen3.5-4B-Q4_K_M.gguf", URL: "Qwen3.5-4B-GGUF/resolve/main/Qwen3.5-4B-Q4_K_M.gguf"},
	{ID: "ia:9b", Nome: "Qwen3.5 9B, mais capaz", Descricao: "Para 16 GB de memória. Fica lento sem placa de vídeo.", Tamanho: 5680000000, Arquivo: "Qwen3.5-9B-Q4_K_M.gguf", URL: "Qwen3.5-9B-GGUF/resolve/main/Qwen3.5-9B-Q4_K_M.gguf"},
}

func itensIA() []Item {
	r := make([]Item, len(modelosIA))
	for i, m := range modelosIA {
		m.Tipo, m.URL = "ia", urlModelos+m.URL
		r[i] = m
	}
	return r
}

var cliente = &http.Client{Transport: &http.Transport{
	Proxy: http.ProxyFromEnvironment, ResponseHeaderTimeout: 45 * time.Second,
	TLSHandshakeTimeout: 20 * time.Second, ForceAttemptHTTP2: true,
}}

func pegar(ctx context.Context, u string, limite int64) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "Farol/"+versao)
	r, err := cliente.Do(req)
	if err != nil {
		return nil, semInternet(err)
	}
	defer r.Body.Close()
	if r.StatusCode != 200 {
		return nil, fmt.Errorf("o servidor %s respondeu %d", req.URL.Host, r.StatusCode)
	}
	return io.ReadAll(io.LimitReader(r.Body, limite))
}

func semInternet(err error) error {
	if errors.Is(err, context.Canceled) {
		return err
	}
	var u *url.Error
	if errors.As(err, &u) {
		if e, x := url.Parse(u.URL); x == nil {
			return errors.New("sem conexão com " + e.Host + ". Confira a internet e tente de novo")
		}
	}
	return fmt.Errorf("sem conexão com o servidor de downloads (%w)", err)
}

// ---------- catálogo do Kiwix (OPDS) ----------

type opds struct {
	Entradas []struct {
		Titulo string `xml:"title"`
		Resumo string `xml:"summary"`
		Idioma string `xml:"language"`
		Nome   string `xml:"name"`
		Sabor  string `xml:"flavour"`
		Links  []struct {
			Rel     string `xml:"rel,attr"`
			Tipo    string `xml:"type,attr"`
			Href    string `xml:"href,attr"`
			Tamanho int64  `xml:"length,attr"`
		} `xml:"link"`
	} `xml:"entry"`
}

type Catalogo struct {
	app    *App
	mu     sync.Mutex
	itens  []Item
	quando time.Time
}

type fotoCatalogo struct {
	itens  []Item
	quando *time.Time
}

func lerOPDS(b []byte) ([]Item, error) {
	var o opds
	if err := xml.Unmarshal(b, &o); err != nil {
		return nil, fmt.Errorf("catálogo ilegível: %w", err)
	}
	var r []Item
	for _, e := range o.Entradas {
		for _, l := range e.Links {
			if !strings.Contains(l.Rel, "acquisition") || !strings.HasPrefix(l.Href, "https://") {
				continue
			}
			u := strings.TrimSuffix(l.Href, ".meta4")
			arq := path.Base(u)
			if !strings.HasSuffix(arq, ".zim") || !nomeSeguro(arq) {
				continue
			}
			it := Item{ID: "zim:" + arq, Tipo: "zim", Nome: e.Titulo, Descricao: e.Resumo,
				Idioma: e.Idioma, Tamanho: l.Tamanho, Arquivo: arq, URL: u}
			switch e.Sabor {
			case "maxi":
				it.Nota = "completo"
			case "nopic":
				it.Nota = "sem fotos"
			case "mini":
				it.Nota = "só resumos"
			}
			r = append(r, it)
			break
		}
	}
	return r, nil
}

var reNome = regexp.MustCompile(`^[\p{L}\p{N} ._()+-]+$`)

func nomeSeguro(s string) bool {
	return s != "" && len(s) < 200 && !strings.HasPrefix(s, ".") && !strings.Contains(s, "..") && reNome.MatchString(s)
}

func (c *Catalogo) obter(ctx context.Context, atualizar bool) (fotoCatalogo, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	cache := c.app.caminho("dados", "catalogo.json")
	if c.itens == nil {
		var s struct {
			Itens  []Item
			Quando time.Time
		}
		if b, err := os.ReadFile(cache); err == nil && json.Unmarshal(b, &s) == nil {
			c.itens, c.quando = s.Itens, s.Quando
		}
	}
	var falha error
	if atualizar || len(c.itens) == 0 {
		ctx, cancel := context.WithTimeout(ctx, 90*time.Second)
		defer cancel()
		b, err := pegar(ctx, urlKiwixCatalogo+"?lang=por,eng&count=-1", 64<<20)
		var novos []Item
		if err == nil {
			novos, err = lerOPDS(b)
		}
		if err == nil && len(novos) == 0 {
			err = errors.New("o catálogo veio vazio")
		}
		if err != nil {
			falha = err
		} else {
			c.itens, c.quando = novos, time.Now()
			b, _ := json.Marshal(map[string]any{"Itens": novos, "Quando": c.quando})
			_ = gravarSeguro(cache, b)
		}
	}
	f := fotoCatalogo{itens: itensIA()}
	if !c.quando.IsZero() {
		q := c.quando
		f.quando = &q
	}
	for _, rec := range recomendados {
		re := regexp.MustCompile(rec.re)
		var ach *Item
		for i := range c.itens {
			if re.MatchString(c.itens[i].Arquivo) && (ach == nil || c.itens[i].Arquivo > ach.Arquivo) {
				ach = &c.itens[i]
			}
		}
		if ach != nil {
			x := *ach
			x.Grupo, x.Nome, x.Nota = rec.grupo, rec.nome, rec.nota
			f.itens = append(f.itens, x)
		}
	}
	for _, i := range c.itens { // o resto do acervo em português
		if !strings.Contains(i.Idioma, "por") {
			continue
		}
		dup := false
		for _, j := range f.itens {
			dup = dup || j.ID == i.ID
		}
		if !dup {
			f.itens = append(f.itens, i)
		}
	}
	return f, falha
}

func (c *Catalogo) achar(ctx context.Context, id string) (*Item, error) {
	f, err := c.obter(ctx, false)
	for i := range f.itens {
		if f.itens[i].ID == id {
			return &f.itens[i], nil
		}
	}
	if err != nil {
		return nil, err
	}
	return nil, errors.New("item não encontrado no catálogo: " + id)
}
