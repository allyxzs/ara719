package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

func escreverJSON(w http.ResponseWriter, status int, valor any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(valor)
}

func novoMux() *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		io.WriteString(w, paginaHTML)
	})
	mux.HandleFunc("GET /api/health", func(w http.ResponseWriter, r *http.Request) {
		escreverJSON(w, http.StatusOK, map[string]any{
			"status": "ok", "agente": "ARA 719", "nome": "Regressão Visual", "versao": versao,
		})
	})
	mux.HandleFunc("GET /api/demo", func(w http.ResponseWriter, r *http.Request) {
		antes, depois := CenaDemo()
		escreverJSON(w, http.StatusOK, map[string]any{
			"antes": antes.EscreverP3(), "depois": depois.EscreverP3(),
			"resultado": resultadoDemo(),
		})
	})
	mux.HandleFunc("POST /api/comparar", func(w http.ResponseWriter, r *http.Request) {
		var pedido struct {
			Antes      string   `json:"antes"`
			Depois     string   `json:"depois"`
			Limiar     *int     `json:"limiar"`
			Tolerancia *float64 `json:"tolerancia"`
		}
		decodificador := json.NewDecoder(io.LimitReader(r.Body, 32<<20))
		if err := decodificador.Decode(&pedido); err != nil {
			escreverJSON(w, http.StatusBadRequest, map[string]any{"erro": "JSON inválido: " + err.Error()})
			return
		}
		limiar := demoLimiar
		if pedido.Limiar != nil {
			limiar = *pedido.Limiar
		}
		tolerancia := demoTolerancia
		if pedido.Tolerancia != nil {
			tolerancia = *pedido.Tolerancia
		}
		antes, err := ParsePPM([]byte(pedido.Antes))
		if err != nil {
			escreverJSON(w, http.StatusBadRequest, map[string]any{"erro": "antes: " + err.Error()})
			return
		}
		depois, err := ParsePPM([]byte(pedido.Depois))
		if err != nil {
			escreverJSON(w, http.StatusBadRequest, map[string]any{"erro": "depois: " + err.Error()})
			return
		}
		resultado, err := Comparar(antes, depois, limiar, tolerancia)
		if err != nil {
			escreverJSON(w, http.StatusBadRequest, map[string]any{"erro": err.Error()})
			return
		}
		escreverJSON(w, http.StatusOK, resultado)
	})
	return mux
}

func servir(porta int) error {
	endereco := fmt.Sprintf("127.0.0.1:%d", porta)
	fmt.Printf("ARA 719 — mesa de luz em http://%s (só local, Ctrl+C para apagar)\n", endereco)
	return http.ListenAndServe(endereco, novoMux())
}
