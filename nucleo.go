package main

// Núcleo do ARA 247 — Blogs em Rede.
// Publicação e descoberta entre blogs, 100% local: blogroll recíproco,
// blogs citados fora da rede, calendário de posts e quem está parado.
// Nenhum blog é acessado de verdade — só os dados que você colar ou o
// arquivo JSON que indicar. Segredos são mascarados na saída.

import (
	"fmt"
	"regexp"
	"sort"
	"strings"
	"time"
)

const Versao = "1.0.0"
const Porta = 2470

var referenciaPadrao = time.Date(2026, 12, 16, 0, 0, 0, 0, time.UTC)

var (
	reSegredo = regexp.MustCompile(`(?i)\b(senha|token|chave|api[_-]?key|segredo|password)\s*[:=]\s*\S+`)
	reEmail   = regexp.MustCompile(`[\w.+-]+@[\w-]+\.[\w.]+`)
)

// Mascarar esconde segredos e e-mails: nunca ecoa o valor inteiro.
func Mascarar(texto string) string {
	texto = reSegredo.ReplaceAllString(texto, "$1=•••")
	return reEmail.ReplaceAllStringFunc(texto, func(m string) string {
		partes := strings.SplitN(m, "@", 2)
		return string([]rune(partes[0])[0]) + "•••@" + partes[1]
	})
}

type PostEntrada struct {
	Titulo    string   `json:"titulo"`
	Data      string   `json:"data"`
	Tags      []string `json:"tags"`
	LinksPara []string `json:"links_para"`
}

type BlogEntrada struct {
	Nome      string        `json:"nome"`
	URL       string        `json:"url"`
	Descricao string        `json:"descricao"`
	Posts     []PostEntrada `json:"posts"`
}

type Entrada struct {
	Referencia string        `json:"referencia"`
	Blogs      []BlogEntrada `json:"blogs"`
}

type Blog struct {
	Nome       string   `json:"nome"`
	URL        string   `json:"url"`
	Descricao  string   `json:"descricao"`
	Posts      int      `json:"posts"`
	UltimoPost string   `json:"ultimo_post"`
	DiasParado int      `json:"dias_parado"`
	Parado     bool     `json:"parado"`
	Tags       []string `json:"tags"`
	LinkaPara  []string `json:"linka_para"`
	RecebeDe   []string `json:"recebe_de"`
	Reciprocos []string `json:"reciprocos"`
	SemRetorno []string `json:"sem_retorno"`
}

type Aresta struct {
	De        string `json:"de"`
	Para      string `json:"para"`
	Reciproca bool   `json:"reciproca"`
}

type Tag struct {
	Nome  string `json:"nome"`
	Posts int    `json:"posts"`
}

type DiaCalendario struct {
	Data  string `json:"data"`
	Posts int    `json:"posts"`
}

type Resultado struct {
	Agente        string          `json:"agente"`
	Referencia    string          `json:"referencia"`
	TotalBlogs    int             `json:"total_blogs"`
	TotalPosts    int             `json:"total_posts"`
	Blogs         []Blog          `json:"blogs"`
	Arestas       []Aresta        `json:"arestas"`
	Descobertos   []string        `json:"descobertos"`
	Tags          []Tag           `json:"tags"`
	Calendario    []DiaCalendario `json:"calendario"`
	PostsPorMes   map[string]int  `json:"posts_por_mes"`
	Parados       []string        `json:"parados"`
	Reciprocidade int             `json:"reciprocidade_pct"`
	Saude         int             `json:"saude"`
	Recomendacoes []string        `json:"recomendacoes"`
}

func analisarData(s string) (time.Time, bool) {
	t, err := time.Parse("2006-01-02", strings.TrimSpace(s))
	return t, err == nil
}

func conjunto(itens []string) map[string]bool {
	m := map[string]bool{}
	for _, i := range itens {
		m[i] = true
	}
	return m
}

func ordenado(m map[string]bool) []string {
	saida := make([]string, 0, len(m))
	for k := range m {
		saida = append(saida, k)
	}
	sort.Strings(saida)
	return saida
}

// Analisar monta a rede: nós, arestas, reciprocidade, calendário e saúde.
func Analisar(entrada Entrada) Resultado {
	referencia := referenciaPadrao
	if t, ok := analisarData(entrada.Referencia); ok {
		referencia = t
	}
	naRede := map[string]bool{}
	for _, b := range entrada.Blogs {
		naRede[b.Nome] = true
	}

	linka := map[string]map[string]bool{}  // de -> para (na rede)
	recebe := map[string]map[string]bool{} // para -> de
	descobertos := map[string]bool{}
	tagsContagem := map[string]int{}
	postsPorDia := map[string]int{}
	postsPorMes := map[string]int{}
	totalPosts := 0

	blogs := make([]Blog, 0, len(entrada.Blogs))
	for _, bruto := range entrada.Blogs {
		blog := Blog{
			Nome:      Mascarar(bruto.Nome),
			URL:       Mascarar(bruto.URL),
			Descricao: Mascarar(bruto.Descricao),
			Posts:     len(bruto.Posts),
		}
		tags := map[string]bool{}
		var ultimo time.Time
		for _, post := range bruto.Posts {
			totalPosts++
			for _, tag := range post.Tags {
				tags[tag] = true
				tagsContagem[tag]++
			}
			if t, ok := analisarData(post.Data); ok {
				if t.After(ultimo) {
					ultimo = t
				}
				postsPorDia[t.Format("2006-01-02")]++
				postsPorMes[t.Format("2006-01")]++
			}
			for _, alvo := range post.LinksPara {
				if alvo == bruto.Nome {
					continue
				}
				if !naRede[alvo] {
					descobertos[alvo] = true
					continue
				}
				if linka[bruto.Nome] == nil {
					linka[bruto.Nome] = map[string]bool{}
				}
				if recebe[alvo] == nil {
					recebe[alvo] = map[string]bool{}
				}
				linka[bruto.Nome][alvo] = true
				recebe[alvo][bruto.Nome] = true
			}
		}
		blog.Tags = ordenado(tags)
		if !ultimo.IsZero() {
			blog.UltimoPost = ultimo.Format("2006-01-02")
			blog.DiasParado = int(referencia.Sub(ultimo).Hours() / 24)
			if blog.DiasParado < 0 {
				blog.DiasParado = 0
			}
		} else {
			blog.DiasParado = 999
		}
		blog.Parado = blog.DiasParado > 30
		blogs = append(blogs, blog)
	}

	arestas := []Aresta{}
	reciprocas := 0
	for i := range blogs {
		nome := blogs[i].Nome
		blogs[i].LinkaPara = ordenado(linka[nome])
		blogs[i].RecebeDe = ordenado(recebe[nome])
		for _, alvo := range blogs[i].LinkaPara {
			if linka[alvo][nome] {
				blogs[i].Reciprocos = append(blogs[i].Reciprocos, alvo)
			} else {
				blogs[i].SemRetorno = append(blogs[i].SemRetorno, alvo)
			}
		}
		if blogs[i].Reciprocos == nil {
			blogs[i].Reciprocos = []string{}
		}
		if blogs[i].SemRetorno == nil {
			blogs[i].SemRetorno = []string{}
		}
	}
	// Arestas únicas (par ordenado), marcando reciprocidade.
	vistos := map[string]bool{}
	for de, alvos := range linka {
		for para := range alvos {
			chave := de + "→" + para
			inversa := para + "→" + de
			if vistos[chave] || vistos[inversa] {
				continue
			}
			vistos[chave] = true
			rec := linka[para][de]
			if rec {
				reciprocas++
			}
			// Direção canônica (alfabética) p/ saída determinística.
			a, b := de, para
			if b < a {
				a, b = b, a
			}
			arestas = append(arestas, Aresta{De: a, Para: b, Reciproca: rec})
		}
	}
	sort.Slice(arestas, func(i, j int) bool {
		if arestas[i].De != arestas[j].De {
			return arestas[i].De < arestas[j].De
		}
		return arestas[i].Para < arestas[j].Para
	})
	sort.Slice(blogs, func(i, j int) bool { return blogs[i].Nome < blogs[j].Nome })

	reciprocidade := 0
	if len(arestas) > 0 {
		reciprocidade = int(float64(reciprocas)*100/float64(len(arestas)) + 0.5)
	}

	tags := []Tag{}
	for nome, n := range tagsContagem {
		tags = append(tags, Tag{Nome: nome, Posts: n})
	}
	sort.Slice(tags, func(i, j int) bool {
		if tags[i].Posts != tags[j].Posts {
			return tags[i].Posts > tags[j].Posts
		}
		return tags[i].Nome < tags[j].Nome
	})

	// Calendário: últimas 12 semanas (84 dias) até a referência.
	calendario := []DiaCalendario{}
	for d := 83; d >= 0; d-- {
		dia := referencia.AddDate(0, 0, -d)
		chave := dia.Format("2006-01-02")
		calendario = append(calendario, DiaCalendario{Data: chave, Posts: postsPorDia[chave]})
	}

	parados := []string{}
	for _, b := range blogs {
		if b.Parado {
			parados = append(parados, b.Nome)
		}
	}
	descobertosLista := ordenado(descobertos)

	ativos := len(blogs) - len(parados)
	saude := 0
	if len(blogs) > 0 {
		saude = int(float64(reciprocidade)*0.5 +
			float64(ativos)*100/float64(len(blogs))*0.5 + 0.5)
	}

	recomendacoes := []string{}
	for _, b := range blogs {
		if b.Parado {
			recomendacoes = append(recomendacoes, fmt.Sprintf(
				"%s está parado há %d dias — um post curto reativa o blogroll inteiro.",
				b.Nome, b.DiasParado))
		}
		for _, alvo := range b.SemRetorno {
			recomendacoes = append(recomendacoes, fmt.Sprintf(
				"%s linka para %s sem retorno: comente por lá ou peça o blogroll.",
				b.Nome, alvo))
		}
	}
	for _, nome := range descobertosLista {
		recomendacoes = append(recomendacoes, fmt.Sprintf(
			"%s é citado mas não está na rede — convide para o blogroll.", nome))
	}
	if recomendacoes == nil {
		recomendacoes = []string{}
	}

	return Resultado{
		Agente:        "ara247",
		Referencia:    referencia.Format("2006-01-02"),
		TotalBlogs:    len(blogs),
		TotalPosts:    totalPosts,
		Blogs:         blogs,
		Arestas:       arestas,
		Descobertos:   descobertosLista,
		Tags:          tags,
		Calendario:    calendario,
		PostsPorMes:   postsPorMes,
		Parados:       parados,
		Reciprocidade: reciprocidade,
		Saude:         saude,
		Recomendacoes: recomendacoes,
	}
}

// DemoEntrada: dados fictícios fixos da demonstração offline.
func DemoEntrada() Entrada {
	return Entrada{
		Referencia: "2026-12-16",
		Blogs: []BlogEntrada{
			{Nome: "Caderno de Bordo", URL: "cadernodebordo.exemplo",
				Descricao: "viagens lentas e mapas desenhados à mão",
				Posts: []PostEntrada{
					{Titulo: "Três dias de trem pelo interior", Data: "2026-12-12",
						Tags: []string{"viagem", "trem"}, LinksPara: []string{"Panela de Ferro", "Oficina Aberta"}},
					{Titulo: "Como desenho meus mapas", Data: "2026-11-28",
						Tags: []string{"viagem", "desenho"}, LinksPara: []string{"Oficina Aberta"}},
					{Titulo: "Mochila leve, cabeça leve", Data: "2026-11-10",
						Tags: []string{"viagem"}, LinksPara: []string{"Horta na Janela"}},
				}},
			{Nome: "Panela de Ferro", URL: "paneladeferro.exemplo",
				Descricao: "receitas de fogão a lenha",
				Posts: []PostEntrada{
					{Titulo: "Feijão tropeiro de domingo", Data: "2026-12-14",
						Tags: []string{"receita", "domingo"}, LinksPara: []string{"Caderno de Bordo", "Horta na Janela"}},
					{Titulo: "O tempero que veio da viagem", Data: "2026-12-01",
						Tags: []string{"receita", "viagem"}, LinksPara: []string{"Caderno de Bordo"}},
					{Titulo: "Pão de queijo sem segredo", Data: "2026-11-17",
						Tags: []string{"receita"}, LinksPara: []string{"Caderno de Bordo"}},
				}},
			{Nome: "Oficina Aberta", URL: "oficinaaberta.exemplo",
				Descricao: "marcenaria e consertos caseiros",
				Posts: []PostEntrada{
					{Titulo: "Restaurando uma cadeira de palhinha", Data: "2026-12-08",
						Tags: []string{"marcenaria", "restauro"}, LinksPara: []string{"Caderno de Bordo", "Arquivo Vivo"}},
					{Titulo: "Ferramentas que valem o preço", Data: "2026-11-20",
						Tags: []string{"marcenaria"}, LinksPara: []string{"Caderno de Bordo"}},
				}},
			{Nome: "Horta na Janela", URL: "hortanajanela.exemplo",
				Descricao: "temperos e hortaliças em apartamento",
				Posts: []PostEntrada{
					{Titulo: "Manjericão o ano inteiro", Data: "2026-10-26",
						Tags: []string{"horta", "receita"}, LinksPara: []string{"Panela de Ferro"}},
					{Titulo: "Terra boa sem gastar muito", Data: "2026-10-05",
						Tags: []string{"horta"}, LinksPara: []string{}},
				}},
			{Nome: "Arquivo Vivo", URL: "arquivovivo.exemplo",
				Descricao: "história oral do bairro",
				Posts: []PostEntrada{
					{Titulo: "A padaria de 1962", Data: "2026-12-15",
						Tags: []string{"história", "bairro"}, LinksPara: []string{"Oficina Aberta", "Memória do Rio"}},
					{Titulo: "Fotos da rua principal", Data: "2026-11-30",
						Tags: []string{"história", "foto"}, LinksPara: []string{"Oficina Aberta"}},
					{Titulo: "Quem lembra do cinema?", Data: "2026-11-15",
						Tags: []string{"história", "bairro"}, LinksPara: []string{"Memória do Rio"}},
				}},
		},
	}
}

// Demo analisa os dados fictícios fixos.
func Demo() Resultado { return Analisar(DemoEntrada()) }
