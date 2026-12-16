package main

// Servidor local: só 127.0.0.1, corpo limitado, sem rede externa.

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

const maxCorpo = 1 << 20

func escreverJSON(w http.ResponseWriter, status int, valor any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(valor)
}

func erroJSON(w http.ResponseWriter, status int, mensagem string) {
	escreverJSON(w, status, map[string]any{"erro": mensagem})
}

func novoMux() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			erroJSON(w, 404, "rota não encontrada")
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = io.WriteString(w, pagina)
	})
	mux.HandleFunc("/api/health", func(w http.ResponseWriter, r *http.Request) {
		escreverJSON(w, 200, map[string]any{
			"ok": true, "agente": "ara247", "porta": Porta})
	})
	mux.HandleFunc("/api/demo", func(w http.ResponseWriter, r *http.Request) {
		escreverJSON(w, 200, Demo())
	})
	mux.HandleFunc("/api/analisar", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			erroJSON(w, 405, "use POST com o JSON dos blogs")
			return
		}
		var entrada Entrada
		dec := json.NewDecoder(io.LimitReader(r.Body, maxCorpo))
		if err := dec.Decode(&entrada); err != nil {
			erroJSON(w, 400, "JSON inválido: "+err.Error())
			return
		}
		escreverJSON(w, 200, Analisar(entrada))
	})
	return mux
}

func serve() error {
	fmt.Printf("ARA 247 em http://127.0.0.1:%d (Ctrl+C para parar)\n", Porta)
	return http.ListenAndServe(fmt.Sprintf("127.0.0.1:%d", Porta), novoMux())
}
