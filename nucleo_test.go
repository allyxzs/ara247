package main

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestDemoDeterministica(t *testing.T) {
	a, _ := json.Marshal(Demo())
	b, _ := json.Marshal(Demo())
	if string(a) != string(b) {
		t.Fatal("demo não determinística")
	}
	d := Demo()
	if d.TotalBlogs != 5 || d.TotalPosts != 13 {
		t.Fatalf("totais inesperados: %d blogs, %d posts", d.TotalBlogs, d.TotalPosts)
	}
}

func TestReciprocidadeEDescobertos(t *testing.T) {
	d := Demo()
	if len(d.Descobertos) != 1 || d.Descobertos[0] != "Memória do Rio" {
		t.Fatalf("descobertos: %v", d.Descobertos)
	}
	// Ligações: Caderno↔Panela, Caderno↔Oficina, Panela→Horta,
	// Caderno→Horta, Oficina↔Arquivo, Horta→Panela(recíproca c/ Panela→Horta)
	// = 5 pares, 4 recíprocos = 80%.
	if d.Reciprocidade != 80 {
		t.Fatalf("reciprocidade = %d, esperado 80", d.Reciprocidade)
	}
}

func TestBlogParado(t *testing.T) {
	d := Demo()
	if len(d.Parados) != 1 || d.Parados[0] != "Horta na Janela" {
		t.Fatalf("parados: %v", d.Parados)
	}
	for _, b := range d.Blogs {
		if b.Nome == "Horta na Janela" && b.DiasParado != 51 {
			t.Fatalf("dias parado = %d, esperado 51", b.DiasParado)
		}
	}
}

func TestCalendarioETags(t *testing.T) {
	d := Demo()
	if len(d.Calendario) != 84 {
		t.Fatalf("calendário com %d dias", len(d.Calendario))
	}
	soma := 0
	for _, dia := range d.Calendario {
		soma += dia.Posts
	}
	if soma != d.TotalPosts {
		t.Fatalf("calendário soma %d, posts %d", soma, d.TotalPosts)
	}
	if len(d.Tags) == 0 || d.Tags[0].Nome != "receita" {
		t.Fatalf("tag principal: %+v", d.Tags)
	}
}

func TestMascaramento(t *testing.T) {
	r := Analisar(Entrada{Blogs: []BlogEntrada{{
		Nome: "Blog token=segredo123", URL: "x.exemplo",
		Descricao: "fale com ana@exemplo.com",
		Posts:     []PostEntrada{{Titulo: "Oi", Data: "2026-12-01"}},
	}}})
	dados, _ := json.Marshal(r)
	if strings.Contains(string(dados), "segredo123") ||
		strings.Contains(string(dados), "ana@exemplo") {
		t.Fatalf("segredo vazou: %s", dados)
	}
}

func TestGraficoDeterministico(t *testing.T) {
	if GraficoSVG(Demo()) != GraficoSVG(Demo()) {
		t.Fatal("gráfico não determinístico")
	}
	if !strings.Contains(GraficoSVG(Demo()), "Panela de Ferro") {
		t.Fatal("gráfico sem blogs")
	}
}
