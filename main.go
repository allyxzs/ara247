package main

// ARA 247 — Blogs em Rede (CLI + servidor local 127.0.0.1:2470).

import (
	"encoding/json"
	"fmt"
	"os"
)

const ajuda = `ARA 247 · Blogs em Rede — publicação e descoberta entre blogs.

Uso:
  ara247 demo                     demonstração offline (JSON)
  ara247 analisar <arquivo.json>  rede, blogroll e calendário (JSON)
  ara247 grafico [saida.svg]      posts por blog
  ara247 serve                    página em 127.0.0.1:2470
  ara247 --version                versão

Nenhum blog externo é acessado. Segredos sempre mascarados (•••).
`

func imprimirJSON(valor any) error {
	dados, err := json.MarshalIndent(valor, "", " ")
	if err != nil {
		return err
	}
	fmt.Println(string(dados))
	return nil
}

func executar(args []string) error {
	comando := "ajuda"
	if len(args) > 0 {
		comando = args[0]
	}
	switch comando {
	case "ajuda", "-h", "--help":
		fmt.Print(ajuda)
		return nil
	case "--version":
		fmt.Println("ara247", Versao)
		return nil
	case "demo":
		return imprimirJSON(Demo())
	case "analisar":
		if len(args) < 2 {
			return fmt.Errorf("uso: ara247 analisar <arquivo.json>")
		}
		conteudo, err := os.ReadFile(args[1])
		if err != nil {
			return fmt.Errorf("não li %s: %w", args[1], err)
		}
		var entrada Entrada
		if err := json.Unmarshal(conteudo, &entrada); err != nil {
			return fmt.Errorf("JSON inválido: %w", err)
		}
		return imprimirJSON(Analisar(entrada))
	case "grafico":
		destino := "assets/grafico.svg"
		if len(args) > 1 {
			destino = args[1]
		}
		if err := os.WriteFile(destino, []byte(GraficoSVG(Demo())), 0o644); err != nil {
			return err
		}
		fmt.Println("gráfico gravado em", destino)
		return nil
	case "serve":
		return serve()
	default:
		return fmt.Errorf("comando desconhecido: %s\n\n%s", comando, ajuda)
	}
}

func main() {
	if err := executar(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
