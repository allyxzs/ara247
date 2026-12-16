package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHealthEDemo(t *testing.T) {
	servidor := httptest.NewServer(novoMux())
	defer servidor.Close()

	resp, err := http.Get(servidor.URL + "/api/health")
	if err != nil {
		t.Fatal(err)
	}
	var health map[string]any
	_ = json.NewDecoder(resp.Body).Decode(&health)
	if health["ok"] != true || health["agente"] != "ara247" ||
		health["porta"] != float64(2470) {
		t.Fatalf("health: %v", health)
	}

	resp, err = http.Get(servidor.URL + "/api/demo")
	if err != nil {
		t.Fatal(err)
	}
	var demo Resultado
	_ = json.NewDecoder(resp.Body).Decode(&demo)
	if demo.TotalBlogs != 5 {
		t.Fatalf("demo: %+v", demo)
	}

	resp, err = http.Get(servidor.URL + "/")
	if err != nil {
		t.Fatal(err)
	}
	corpo := make([]byte, 8192)
	n, _ := resp.Body.Read(corpo)
	if !strings.Contains(string(corpo[:n]), "Blogs") {
		t.Fatal("página sem título")
	}
}

func TestPostAnalisar(t *testing.T) {
	servidor := httptest.NewServer(novoMux())
	defer servidor.Close()
	dados, _ := json.Marshal(DemoEntrada())
	resp, err := http.Post(servidor.URL+"/api/analisar",
		"application/json", strings.NewReader(string(dados)))
	if err != nil {
		t.Fatal(err)
	}
	var r Resultado
	_ = json.NewDecoder(resp.Body).Decode(&r)
	if r.Saude != Demo().Saude {
		t.Fatalf("saúde POST %d != demo %d", r.Saude, Demo().Saude)
	}
}
