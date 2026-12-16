# ARA 247 — Blogs em Rede

![Demonstração do ARA 247](assets/demo.gif)

<img src="assets/logo.svg" width="96" alt="Logo: nós de blogs ligados em rede lima">

> **Publicação e descoberta entre blogs — quem linka quem, quem parou,
> quem falta convidar.**

O ARA 247 monta o mapa da sua rede de blogs: o **blogroll em nós** com
ligações recíprocas e sem retorno, os blogs **citados mas fora da rede**
(descobertos), quem está **parado** há mais de 30 dias, o **calendário de
posts** das últimas 12 semanas e as **tags** que costuram a conversa. Tudo
na sua máquina: nenhum blog é acessado de verdade.

![Rede grafite-lima do ARA 247](assets/print.png)

## O que ele faz

- **Blogroll em nós** — cada blog é um nó (tamanho = posts); linha cheia é
  link recíproco, tracejada âmbar é link sem retorno, nó vermelho é blog
  parado. Clique num nó para destacar as ligações dele.
- **Reciprocidade** — percentual das ligações que têm retorno: a saúde
  social da rede.
- **Descobertos** — blogs citados nos posts mas que ainda não entraram no
  blogroll: os próximos convites.
- **Calendário de posts** — grade das últimas 12 semanas + posts por mês,
  para enxergar ritmo e buracos.
- **Tags da rede** — os temas que mais aparecem entre todos os blogs.
- **Privacidade** — segredos (`token=...`) e e-mails são mascarados.

## Demo conferida (offline, dados fictícios)

```console
$ ./bin/ara247 demo
{
 "agente": "ara247",
 "referencia": "2026-12-16",
 "total_blogs": 5,
 "total_posts": 13,
 "descobertos": ["Memória do Rio"],
 "parados": ["Horta na Janela"],
 "reciprocidade_pct": 80,
 "saude": 80,
 ...
}
```

Cinco blogs de bairro se linkando: 80% de reciprocidade, mas a “Horta na
Janela” parou há 51 dias e o “Memória do Rio” é citado sem estar na rede —
dois próximos passos óbvios.

![Posts por blog](assets/grafico.svg)

## Como rodar

Requer Go 1.22+ (só biblioteca padrão, zero dependências).

```bash
./bin/ara247 demo                               # demonstração
./bin/ara247 analisar exemplo/blogs-exemplo.json
./bin/ara247 grafico assets/grafico.svg
./bin/ara247 serve                              # http://127.0.0.1:2470
make check                                      # vet + testes + diff
```

## Formato de entrada

```json
{
  "referencia": "2026-12-16",
  "blogs": [{
    "nome": "Caderno de Bordo", "url": "cadernodebordo.exemplo",
    "descricao": "viagens lentas",
    "posts": [{
      "titulo": "Três dias de trem", "data": "2026-12-12",
      "tags": ["viagem", "trem"],
      "links_para": ["Panela de Ferro", "Oficina Aberta"]
    }]
  }]
}
```

`links_para` aceita nomes fora da lista de blogs — eles viram
“descobertos”.

## API local

| Rota | O que devolve |
|---|---|
| `GET /api/health` | `{"ok":true,"agente":"ara247","porta":2470}` |
| `GET /api/demo` | análise da demonstração |
| `POST /api/analisar` | análise do JSON enviado no corpo |

O servidor escuta só em `127.0.0.1:2470`.

## Testes

```bash
go test ./... -count=1   # 8 testes
```

Cobrem núcleo (reciprocidade, descobertos, parado, calendário, tags,
mascaramento, determinismo) e servidor (health, demo, POST, página).

## Privacidade

Local e privado por desenho: sem rede externa, sem CDN, sem telemetria.
O agente analisa os dados que você colar ou o arquivo que indicar —
nenhum blog é visitado.

## Licença

MIT © 2026 allyxzs
