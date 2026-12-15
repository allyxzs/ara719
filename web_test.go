package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestServidorHealthEPagina(t *testing.T) {
	servidor := httptest.NewServer(novoMux())
	defer servidor.Close()

	resp, err := http.Get(servidor.URL + "/api/health")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var saude map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&saude); err != nil {
		t.Fatal(err)
	}
	if saude["status"] != "ok" || saude["agente"] != "ARA 719" {
		t.Fatalf("health inesperado: %v", saude)
	}

	resp2, err := http.Get(servidor.URL + "/")
	if err != nil {
		t.Fatal(err)
	}
	defer resp2.Body.Close()
	corpo := make([]byte, 1<<20)
	n, _ := resp2.Body.Read(corpo)
	pagina := string(corpo[:n])
	for _, trecho := range []string{"mesa de luz", "neg-antes", "piscar", "grade de calor"} {
		if !strings.Contains(pagina, trecho) {
			t.Fatalf("página sem %q", trecho)
		}
	}
}

func TestServidorDemoEComparar(t *testing.T) {
	servidor := httptest.NewServer(novoMux())
	defer servidor.Close()

	resp, err := http.Get(servidor.URL + "/api/demo")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var demo struct {
		Antes     string    `json:"antes"`
		Depois    string    `json:"depois"`
		Resultado Resultado `json:"resultado"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&demo); err != nil {
		t.Fatal(err)
	}
	if demo.Resultado.PixelsAlterados != 312 || !strings.HasPrefix(demo.Antes, "P3") {
		t.Fatalf("demo da API inesperada: %+v", demo.Resultado)
	}

	pedido, _ := json.Marshal(map[string]any{
		"antes": demo.Antes, "depois": demo.Depois, "limiar": 255,
	})
	resp2, err := http.Post(servidor.URL+"/api/comparar", "application/json", strings.NewReader(string(pedido)))
	if err != nil {
		t.Fatal(err)
	}
	defer resp2.Body.Close()
	var r Resultado
	if err := json.NewDecoder(resp2.Body).Decode(&r); err != nil {
		t.Fatal(err)
	}
	if r.PixelsAlterados != 0 || r.Veredito != "idênticas" {
		t.Fatalf("limiar 255 deveria zerar: %+v", r)
	}

	// tamanhos diferentes -> 400 com erro claro
	pedido, _ = json.Marshal(map[string]any{
		"antes": "P3 1 1 255 0 0 0", "depois": "P3 2 1 255 0 0 0 0 0 0", "limiar": 8,
	})
	resp3, err := http.Post(servidor.URL+"/api/comparar", "application/json", strings.NewReader(string(pedido)))
	if err != nil {
		t.Fatal(err)
	}
	defer resp3.Body.Close()
	if resp3.StatusCode != http.StatusBadRequest {
		t.Fatalf("esperado 400, veio %d", resp3.StatusCode)
	}
}
