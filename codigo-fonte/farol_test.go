package main

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func appTeste(t *testing.T) *App {
	t.Helper()
	a, err := novoApp(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	a.porta = 18420
	return a
}

func esperar(t *testing.T, a *App) []Tarefa {
	t.Helper()
	for i := 0; i < 400; i++ {
		ts, ok := a.fila.lista(), true
		for _, x := range ts {
			ok = ok && x.Estado != "fila" && x.Estado != "baixando" && x.Estado != "conferindo"
		}
		if ok {
			return ts
		}
		time.Sleep(25 * time.Millisecond)
	}
	t.Fatal("fila travou")
	return nil
}

// A conexão cai no meio duas vezes; o arquivo final tem de sair idêntico.
func TestRetomada(t *testing.T) {
	esperaBase = time.Millisecond
	dados := bytes.Repeat([]byte("farol0123456789"), 300000)
	n := 0
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n++
		if n < 3 {
			ini := 0
			fmt.Sscanf(r.Header.Get("Range"), "bytes=%d-", &ini)
			w.Header().Set("Content-Length", fmt.Sprint(len(dados)-ini))
			if ini > 0 {
				w.Header().Set("Content-Range", fmt.Sprintf("bytes %d-%d/%d", ini, len(dados)-1, len(dados)))
				w.WriteHeader(206)
			}
			w.Write(dados[ini : ini+1200000])
			panic(http.ErrAbortHandler)
		}
		http.ServeContent(w, r, "x", time.Time{}, bytes.NewReader(dados))
	}))
	defer s.Close()
	a := appTeste(t)
	d := a.caminho("biblioteca", "x.zim")
	sha := fmt.Sprintf("%x", sha256.Sum256(dados))
	if err := a.fila.baixar(context.Background(), &Tarefa{}, s.URL, d, sha); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(d)
	if !bytes.Equal(b, dados) || n != 3 {
		t.Fatalf("conteúdo diferente (%d bytes, %d pedidos)", len(b), n)
	}
	if err := a.fila.baixar(context.Background(), &Tarefa{}, s.URL, d+"2", strings.Repeat("0", 64)); err == nil {
		t.Fatal("aceitou arquivo corrompido")
	}
}

func tgz(t *testing.T, f func(*tar.Writer)) string {
	p := filepath.Join(t.TempDir(), "p.tar.gz")
	o, _ := os.Create(p)
	g := gzip.NewWriter(o)
	w := tar.NewWriter(g)
	f(w)
	w.Close()
	g.Close()
	o.Close()
	return p
}

func TestExtrair(t *testing.T) {
	p := tgz(t, func(w *tar.Writer) {
		w.WriteHeader(&tar.Header{Name: "b/libx.so", Typeflag: tar.TypeSymlink, Linkname: "libx.so.1"})
		w.WriteHeader(&tar.Header{Name: "b/libx.so.1", Typeflag: tar.TypeSymlink, Linkname: "libx.so.1.2"})
		w.WriteHeader(&tar.Header{Name: "b/libx.so.1.2", Typeflag: tar.TypeReg, Size: 3, Mode: 0o755})
		w.Write([]byte("abc"))
	})
	d := t.TempDir()
	if err := extrair(p, d); err != nil {
		t.Fatal(err)
	}
	i, err := os.Lstat(filepath.Join(d, "b", "libx.so"))
	if err != nil || !i.Mode().IsRegular() || i.Size() != 3 {
		t.Fatal("o atalho deveria virar cópia", err)
	}
	mau := tgz(t, func(w *tar.Writer) {
		w.WriteHeader(&tar.Header{Name: "../fora", Typeflag: tar.TypeReg, Size: 1})
		w.Write([]byte("x"))
	})
	if extrair(mau, t.TempDir()) == nil {
		t.Fatal("aceitou caminho para fora da pasta")
	}
}

const opdsExemplo = `<?xml version="1.0" encoding="UTF-8"?><feed xmlns="http://www.w3.org/2005/Atom" xmlns:dc="http://purl.org/dc/terms/" xmlns:opds="https://specs.opds.io/opds-1.2">
<entry><id>urn:uuid:1</id><title>Wikipédia</title><summary>Enciclopédia</summary><language>por</language><name>wikipedia_pt_all</name><flavour>nopic</flavour>
<link type="text/html" href="/content/wikipedia_pt_all_nopic_2026-05" /><link rel="http://opds-spec.org/acquisition/open-access" type="application/x-zim" href="https://download.kiwix.org/zim/wikipedia/wikipedia_pt_all_nopic_2026-05.zim.meta4" length="5000000000" /></entry>
<entry><title>Mau</title><language>por</language><link rel="http://opds-spec.org/acquisition/open-access" href="https://x/..%2f.zim.meta4" length="5" /></entry></feed>`

// Percorre o caminho inteiro: catálogo, motor, obra, motor de mapas e corte.
func TestFluxoCompleto(t *testing.T) {
	esperaBase = time.Millisecond
	pl := acharPlataforma(plataforma())
	if pl == nil || pl.id != "linux-amd64" {
		t.Skip("só em linux-amd64")
	}
	motor := func(nome, corpo string) []byte {
		b, _ := os.ReadFile(tgz(t, func(w *tar.Writer) {
			w.WriteHeader(&tar.Header{Name: "pasta/" + nome, Typeflag: tar.TypeReg, Size: int64(len(corpo)), Mode: 0o755})
			w.Write([]byte(corpo))
		}))
		return b
	}
	pm := motor("pmtiles", "#!/bin/sh\ncase \"$*\" in *--dry-run*) echo 'Extract transferred 5 MB (overfetch 0.05) for an archive size of 5.1 MB';; *) printf mapa > \"$3\";; esac\n")
	var s *httptest.Server
	pedidos := []string{}
	s = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		pedidos = append(pedidos, r.URL.Path)
		switch p := r.URL.Path; {
		case p == "/kiwix/":
			fmt.Fprint(w, `<a href="kiwix-tools_linux-x86_64-3.9.0.tar.gz">a</a><a href="kiwix-tools_linux-x86_64-3.10.1-2.tar.gz">b</a><a href="kiwix-tools_win-x86_64-4.0.0.zip">c</a><a href="kiwix-tools_linux-x86_64-musl-9.0.0.tar.gz">d</a>`)
		case strings.HasPrefix(p, "/kiwix/kiwix-tools_linux-x86_64-3.10.1-2"):
			w.Write(motor("kiwix-serve", "#!/bin/sh\nexit 0\n"))
		case p == "/pm":
			fmt.Fprintf(w, `[{"assets":[]},{"assets":[{"name":"go-pmtiles_1.31.2_Linux_arm64.tar.gz","browser_download_url":"x"},{"name":"go-pmtiles_1.31.2_Linux_x86_64.tar.gz","browser_download_url":"%s/pm.tar.gz","digest":"sha256:%x"}]}]`, s.URL, sha256.Sum256(pm))
		case p == "/pm.tar.gz":
			w.Write(pm)
		case strings.HasPrefix(p, "/mapa/") && strings.Contains(p, time.Now().UTC().AddDate(0, 0, -1).Format("20060102")):
			fmt.Fprint(w, "PMTiles....")
		default:
			http.NotFound(w, r)
		}
	}))
	defer s.Close()
	urlKiwixMotores, urlPmtiles, urlMapaMundo = s.URL+"/kiwix/", s.URL+"/pm", s.URL+"/mapa/"
	a := appTeste(t)
	a.fila.porMotor("kiwix", pl.id)
	a.fila.porMapa(Regiao{Nome: "Lisboa e arredores", Zoom: 14, Bbox: [4]float64{-9.5, 38, -9, 39}})
	for _, x := range esperar(t, a) {
		if x.Estado != "pronto" {
			t.Errorf("%s: %s %s", x.Nome, x.Estado, x.Erro)
		}
	}
	if b, _ := os.ReadFile(a.caminho("mapas", "Lisboa e arredores.pmtiles")); string(b) != "mapa" {
		t.Error("mapa não foi gravado", pedidos)
	}
}

func TestEscolhas(t *testing.T) {
	its, err := lerOPDS([]byte(opdsExemplo))
	if err != nil || len(its) != 1 || its[0].URL != "https://download.kiwix.org/zim/wikipedia/wikipedia_pt_all_nopic_2026-05.zim" || its[0].Tamanho != 5e9 {
		t.Fatalf("%v %+v", err, its)
	}
	// nomes reais da versão b11669 do llama.cpp; a "latest" não traz binários
	js := `[{"assets":[{"name":"nightly"}]},{"assets":[{"name":"llama-b11669-bin-win-cpu-arm64.zip"},{"name":"cudart-llama-bin-win-cuda-12.4-x64.zip"},{"name":"llama-b11669-bin-win-cpu-x64.zip","browser_download_url":"W"},{"name":"llama-b11669-bin-macos-arm64.tar.gz","browser_download_url":"M"},{"name":"llama-b11669-bin-ubuntu-vulkan-x64.tar.gz"},{"name":"llama-b11669-bin-ubuntu-x64.tar.gz","browser_download_url":"L"}]}]`
	urlLlamaAnt := urlLlama
	defer func() { urlLlama = urlLlamaAnt }()
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { fmt.Fprint(w, js) }))
	defer s.Close()
	urlLlama = s.URL
	a := appTeste(t)
	for p, q := range map[string]string{"windows-amd64": "W", "darwin-arm64": "M", "linux-amd64": "L"} {
		if u, _, err := a.urlMotor(context.Background(), "llama", acharPlataforma(p)); u != q {
			t.Error(p, u, err)
		}
	}
	if tamanhoDoCorte("Extract transferred 1.3 GB (overfetch 0.05) for an archive size of 1.2 GB") != 1.2e9 {
		t.Error("tamanho do corte")
	}
	var z bytes.Buffer
	w := zip.NewWriter(&z)
	f, _ := w.Create(`..\..\mau.exe`)
	f.Write([]byte("x"))
	w.Close()
	p := filepath.Join(t.TempDir(), "m.zip")
	os.WriteFile(p, z.Bytes(), 0o644)
	if extrair(p, t.TempDir()) == nil {
		t.Error("zip com caminho do Windows passou")
	}
}

func TestProtecoes(t *testing.T) {
	a := appTeste(t)
	h := a.rotas()
	pede := func(met, u, host, remoto, cab string) int {
		r := httptest.NewRequest(met, u, strings.NewReader("{}"))
		r.Host, r.RemoteAddr = host, remoto
		if cab != "" {
			r.Header.Set("X-Farol", cab)
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w.Code
	}
	for _, c := range []struct {
		m, u, h, r, c string
		q             int
	}{
		{"GET", "/api/estado", "localhost:8420", "127.0.0.1:5", "", 200},
		{"GET", "/api/estado", "malicioso.com", "127.0.0.1:5", "", 403},
		{"POST", "/api/baixar", "localhost:8420", "127.0.0.1:5", "", 403},
		{"POST", "/api/baixar", "192.168.1.2:8420", "192.168.1.9:5", "1", 403},
		{"POST", "/api/baixar", "localhost:8420", "127.0.0.1:5", "1", 200},
		{"GET", "/arquivo/documentos/../dados/config.json", "localhost", "127.0.0.1:5", "", 307},
	} {
		if g := pede(c.m, c.u, c.h, c.r, c.c); g != c.q {
			t.Errorf("%s %s de %s por %s: %d, esperava %d", c.m, c.u, c.r, c.h, g, c.q)
		}
	}
	if (Regiao{Nome: "../x", Zoom: 5, Bbox: [4]float64{0, 0, 1, 1}}).valida() == nil {
		t.Error("nome de mapa perigoso aceito")
	}
}

// As perguntas do dia a dia têm de cair no guia certo.
func TestBuscaNosGuias(t *testing.T) {
	g := &Guias{dir: filepath.Join("..", "guias")}
	for q, id := range map[string]string{
		"meu filho engasgou o que eu faço":          "02-engasgo",
		"como tratar uma queimadura":                "04-queimaduras",
		"quantas gotas de água sanitária por litro": "12-agua-segura",
		"pessoa desmaiou e não respira":             "01-parada-cardiaca",
		"cobra picou minha perna":                   "08-picadas-e-venenos",
		"como fazer sabão":                          "21-higiene-e-abrigo-coletivo",
		"dimensionar painel solar e bateria":        "18-solar-e-baterias",
		"receita de soro caseiro":                   "09-diarreia-e-desidratacao",
		"mordida de víbora":                         "08-picadas-e-venenos",
		"quantas gotas de lixívia por litro":        "12-agua-segura",
		"o que fazer num terremoto":                 "23-portugal-riscos",
		"incêndio perto de casa":                    "23-portugal-riscos",
		"picada de peixe-aranha":                    "08-picadas-e-venenos",
		"suspeita de avc":                           "06-infarto-avc-convulsao",
		"torniquete":                                "03-sangramento",
		"como achar o norte sem bússola":            "14-orientacao-e-resgate",
	} {
		r := g.buscar(q, 3)
		if len(r) == 0 || r[0].Guia != id {
			got := []string{}
			for _, x := range r {
				got = append(got, x.Guia+"/"+x.Secao)
			}
			t.Errorf("%q: %v, esperava %s", q, got, id)
		}
	}
}

// Uma obra de saúde tem de vencer a de conserto que só cita a palavra.
func TestRelevancia(t *testing.T) {
	q := palavras("tratar queimadura")
	a := relevancia(q, "Queimadura", "O tratamento de uma queimadura começa com água")
	b := relevancia(q, "Troca da tela do celular com queimadura de imagem", "queimadura de imagem")
	c := relevancia(q, "Bateria", "risco de queimadura")
	if !(a > b && b > c) {
		t.Error(a, b, c)
	}
}

func TestSenhaEFichas(t *testing.T) {
	a := appTeste(t)
	h := a.rotas()
	pede := func(met, u, remoto, corpo string, ck *http.Cookie) *httptest.ResponseRecorder {
		r := httptest.NewRequest(met, u, strings.NewReader(corpo))
		r.Host, r.RemoteAddr = "192.168.1.2:8420", remoto
		r.Header.Set("X-Farol", "1")
		if ck != nil {
			r.AddCookie(ck)
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w
	}
	quer := func(n string, w *httptest.ResponseRecorder, c int) {
		t.Helper()
		if w.Code != c {
			t.Errorf("%s: %d, esperava %d (%s)", n, w.Code, c, w.Body)
		}
	}
	fora, casa := "192.168.1.9:5", "127.0.0.1:5"
	quer("família de fora sem senha criada", pede("GET", "/api/ficha?x=familia", fora, "", nil), 403)
	quer("kit de fora sem senha criada", pede("GET", "/api/ficha?x=kit", fora, "", nil), 200)
	quer("nome de ficha inválido", pede("GET", "/api/ficha?x=../config", casa, "", nil), 404)
	quer("senha curta", pede("POST", "/api/senha", casa, `{"senha":"123"}`, nil), 400)
	quer("criar senha de fora", pede("POST", "/api/senha", fora, `{"senha":"abcdef"}`, nil), 403)
	quer("criar senha", pede("POST", "/api/senha", casa, `{"senha":"farol-azul"}`, nil), 200)
	quer("estado sem entrar", pede("GET", "/api/estado", fora, "", nil), 401)
	quer("documentos sem entrar", pede("GET", "/arquivo/documentos/x.pdf", fora, "", nil), 401)
	quer("guias sempre abertos", pede("GET", "/api/guias", fora, "", nil), 200)
	quer("senha errada", pede("POST", "/api/entrar", fora, `{"senha":"x"}`, nil), 403)
	w := pede("POST", "/api/entrar", fora, `{"senha":"farol-azul"}`, nil)
	quer("entrar", w, 200)
	ck := w.Result().Cookies()[0]
	quer("família com senha", pede("GET", "/api/ficha?x=familia", fora, "", ck), 200)
	quer("salvar", pede("POST", "/api/ficha/salvar?x=familia", fora, `{"rev":0,"dados":{"a":1}}`, ck), 200)
	quer("salvar por cima de versão nova", pede("POST", "/api/ficha/salvar?x=familia", casa, `{"rev":0,"dados":{"a":2}}`, nil), 409)
	if strings.Contains(pede("GET", "/api/estado", casa, "", nil).Body.String(), a.cfg.Senha) {
		t.Error("a senha embaralhada vazou")
	}
	quer("config não troca a senha", pede("POST", "/api/config", casa, `{"rede":true,"senha":""}`, nil), 200)
	if !a.temSenha() || !a.cfg.Rede {
		t.Error("config mexeu na senha ou não ligou a rede")
	}
	for i := 0; i < 5; i++ {
		pede("POST", "/api/entrar", fora, `{"senha":"x"}`, nil)
	}
	quer("trava depois de 5 erros", pede("POST", "/api/entrar", fora, `{"senha":"farol-azul"}`, nil), 429)
	quer("mural", pede("POST", "/api/mural/mudar", casa, `{"nome":"Ana","texto":"Fui buscar água"}`, nil), 200)
	if r := a.recados(); len(r) != 1 || r[0].Nome != "Ana" {
		t.Error("recado não gravado", r)
	}
}

func TestConferirECopiar(t *testing.T) {
	a := appTeste(t)
	z := a.caminho("biblioteca", "a.zim")
	os.WriteFile(z, []byte("conteúdo bom"), 0o644)
	os.WriteFile(a.caminho("guias", "g.md"), []byte("texto"), 0o644)
	os.WriteFile(a.caminho("biblioteca", "b.zim.parcial"), []byte("x"), 0o644)
	ult := func() Tarefa { ts := esperar(t, a); return ts[len(ts)-1] }
	a.fila.porConferencia()
	if x := ult(); x.Estado != "pronto" {
		t.Fatal(x)
	}
	os.WriteFile(a.caminho("guias", "g.md"), []byte("texto editado"), 0o644)
	a.fila.porConferencia()
	if x := ult(); x.Estado != "pronto" {
		t.Fatal("editar um guia não é defeito", x)
	}
	dest := filepath.Join(t.TempDir(), "Farol")
	d := Destino{Caminho: filepath.Dir(dest)}
	a.fila.porCopia(dest, d)
	if x := ult(); x.Estado != "pronto" {
		t.Fatal(x)
	}
	if b, _ := os.ReadFile(filepath.Join(dest, "biblioteca", "a.zim")); string(b) != "conteúdo bom" {
		t.Fatal("cópia diferente")
	}
	if _, err := os.Stat(filepath.Join(dest, "biblioteca", "b.zim.parcial")); err == nil {
		t.Error("copiou download incompleto")
	}
	novo := filepath.Join(dest, "guias", "g.md")
	os.WriteFile(novo, []byte("editado lá"), 0o644)
	os.Chtimes(novo, time.Now(), time.Now().Add(time.Hour))
	a.fila.porCopia(dest, d)
	ult()
	if b, _ := os.ReadFile(novo); string(b) != "editado lá" {
		t.Error("passou por cima de arquivo mais novo")
	}
	os.WriteFile(z, []byte("conteúdo ruim"), 0o644)
	a.fila.porConferencia()
	if x := ult(); x.Estado != "erro" {
		t.Error("não viu o arquivo corrompido", x)
	}
}

func TestJaAberto(t *testing.T) {
	a := appTeste(t)
	s := httptest.NewServer(a.rotas())
	defer s.Close()
	var p int
	fmt.Sscanf(s.URL, "http://127.0.0.1:%d", &p)
	if g := jaAberto(a.base, p); g != p {
		t.Error("não achou o Farol aberto", g)
	}
	if g := jaAberto(a.base+"x", p); g != 0 {
		t.Error("confundiu com o Farol de outra pasta", g)
	}
}
