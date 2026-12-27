package main

import (
	"math"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"unicode"
)

// Guias são arquivos .md na pasta "guias". Cabeçalho opcional:
//
//	titulo: ...
//	tema: ...
//	resumo: ...
//	ordem: 10
//	---
type Guia struct {
	ID     string `json:"id"`
	Titulo string `json:"titulo"`
	Tema   string `json:"tema"`
	Resumo string `json:"resumo"`
	Ordem  int    `json:"-"`
	Texto  string `json:"texto,omitempty"`
}

type Guias struct {
	dir string
	mu  sync.Mutex
}

func (g *Guias) todos() []Guia {
	g.mu.Lock()
	defer g.mu.Unlock()
	var r []Guia
	for _, a := range listar(g.dir, "", ".md") {
		b, err := os.ReadFile(filepath.Join(g.dir, filepath.FromSlash(a.Nome)))
		if err != nil {
			continue
		}
		s := strings.ReplaceAll(strings.TrimPrefix(string(b), "\ufeff"), "\r\n", "\n")
		x := Guia{ID: strings.TrimSuffix(a.Nome, filepath.Ext(a.Nome)), Tema: "Meus guias", Ordem: 1000, Texto: s}
		x.Titulo = strings.ReplaceAll(filepath.Base(x.ID), "-", " ")
		if i := strings.Index(s, "\n---\n"); i > 0 && strings.HasPrefix(s, "titulo:") {
			for _, l := range strings.Split(s[:i], "\n") {
				k, v, _ := strings.Cut(l, ":")
				v = strings.TrimSpace(v)
				switch strings.TrimSpace(k) {
				case "titulo":
					x.Titulo = v
				case "tema":
					x.Tema = v
				case "resumo":
					x.Resumo = v
				case "ordem":
					if n := numeros(v); len(n) > 0 {
						x.Ordem = n[0]
					}
				}
			}
			x.Texto = strings.TrimSpace(s[i+5:])
		}
		r = append(r, x)
	}
	sort.SliceStable(r, func(i, j int) bool { return r[i].Ordem < r[j].Ordem })
	return r
}

func (g *Guias) lista() []Guia {
	r := []Guia{}
	for _, x := range g.todos() {
		x.Texto = ""
		r = append(r, x)
	}
	return r
}

func (g *Guias) achar(id string) *Guia {
	for _, x := range g.todos() {
		if x.ID == id {
			return &x
		}
	}
	return nil
}

var semAcento = strings.NewReplacer("á", "a", "à", "a", "â", "a", "ã", "a", "ä", "a", "é", "e", "ê", "e", "è", "e",
	"í", "i", "î", "i", "ó", "o", "ô", "o", "õ", "o", "ö", "o", "ú", "u", "ü", "u", "ç", "c", "ñ", "n")

var vazias = map[string]bool{}

func init() {
	for _, w := range strings.Fields(`a o as os um uma uns umas de do da dos das em no na nos nas por pelo pela para pra com sem sob sobre e ou mas que se como qual quais quando onde quem quanto quantos eu tu ele ela nos eles elas voce voces me te lhe meu minha seu sua isso isto esse essa este esta aquele ser estar ter haver fazer faco faz fazem posso pode podem devo deve preciso precisa quero sao foi era esta estou estao tem tenho ha nao sim mais menos muito muita ja ainda so tambem ate entre depois antes pessoa pessoas alguem funciona funcionam funcionar serve usar the of and to in is how what`) {
		vazias[w] = true
	}
}

func palavras(s string) []string {
	s = semAcento.Replace(strings.ToLower(s))
	var r []string
	for _, w := range strings.FieldsFunc(s, func(c rune) bool { return !unicode.IsLetter(c) && !unicode.IsNumber(c) }) {
		if len(w) > 1 && !vazias[w] {
			r = append(r, w)
		}
	}
	return r
}

// raiz corta terminações comuns, o suficiente para "queimaduras" achar "queimadura".
func raiz(w string) string {
	for _, f := range []string{"mente", "ou", "eu", "iu", "coes", "cao", "ando", "endo", "indo", "adas", "ados", "idas", "idos", "ada", "ado", "ida", "ido", "oes", "ar", "er", "ir", "as", "os", "es", "a", "o", "e", "s"} {
		if strings.HasSuffix(w, f) && len(w)-len(f) >= 3 {
			return strings.TrimSuffix(w, f)
		}
	}
	return w
}

// Quem fala português do Brasil em Portugal ouve as duas palavras; a busca
// nos guias aceita qualquer uma.
var sinonimos = map[string]string{
	"lixivia": "cloro", "sanitaria": "cloro", "hipoclorito": "cloro",
	"telemovel": "celular", "telefone": "celular", "frigorifico": "geladeira", "arca": "congelador",
	"alforreca": "caravela", "medusa": "caravela", "viva": "caravela", "vibora": "cobra", "mordida": "picada", "mordedura": "picada",
	"lacrau": "escorpiao", "carraca": "carrapato", "terremoto": "sismo", "terramoto": "sismo",
	"hemorragia": "sangramento", "sangrando": "sangramento", "sangrar": "sangramento", "engasgamento": "engasgo",
	"derrame": "avc", "trombose": "avc", "enfarte": "infarto", "penso": "curativo", "enchente": "cheia", "inundacao": "cheia",
	"fumo": "fumaca", "febrao": "febre", "autoclismo": "descarga",
}

func chave(w string) string {
	if s, ok := sinonimos[w]; ok {
		w = s
	} else if s, ok := sinonimos[strings.TrimSuffix(w, "s")]; ok {
		w = s
	}
	return raiz(w)
}

type Trecho struct {
	Guia  string `json:"guia"`
	Tit   string `json:"titulo"`
	Secao string `json:"secao"`
	Texto string `json:"texto"`
	nota  float64
	ordem int
}

// buscar pontua cada seção dos guias (BM25 simples, título vale mais).
func (g *Guias) buscar(q string, max int) []Trecho {
	termos := map[string]bool{}
	for _, w := range palavras(q) {
		termos[chave(w)] = true
	}
	if len(termos) == 0 {
		return []Trecho{}
	}
	type doc struct {
		t   Trecho
		f   map[string]float64
		tam float64
	}
	var ds []doc
	df := map[string]float64{}
	soma := 0.0
	for _, x := range g.todos() {
		for i, s := range strings.Split("\n"+x.Texto, "\n## ") {
			sec, corpo := "", strings.TrimSpace(s)
			if i > 0 {
				sec, corpo, _ = strings.Cut(s, "\n")
				corpo = strings.TrimSpace(corpo)
			}
			if corpo == "" {
				continue
			}
			d := doc{t: Trecho{Guia: x.ID, Tit: x.Titulo, Secao: sec, Texto: corpo, ordem: i}, f: map[string]float64{}}
			ps := palavras(corpo)
			d.tam = float64(len(ps))
			for _, w := range ps {
				d.f[chave(w)]++
			}
			for _, w := range palavras(x.Titulo + " " + x.Resumo) {
				d.f[chave(w)] += 3
			}
			for _, w := range palavras(sec) {
				d.f[chave(w)] += 4
			}
			for t := range termos {
				if d.f[t] > 0 {
					df[t]++
				}
			}
			soma += d.tam
			ds = append(ds, d)
		}
	}
	if len(ds) == 0 {
		return []Trecho{}
	}
	med, n := soma/float64(len(ds)), float64(len(ds))
	r := []Trecho{}
	for _, d := range ds {
		for t := range termos {
			if f := d.f[t]; f > 0 {
				d.t.nota += math.Log(1+(n-df[t]+0.5)/(df[t]+0.5)) * f * 2.2 / (f + 1.2*(0.25+0.75*d.tam/med))
			}
		}
		if d.t.nota > 0 {
			r = append(r, d.t)
		}
	}
	sort.SliceStable(r, func(i, j int) bool { return r[i].nota > r[j].nota })
	if len(r) > max {
		r = r[:max]
	}
	return r
}
