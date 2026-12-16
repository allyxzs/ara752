package main

import (
	"encoding/json"
	"fmt"
	"net/http"
)

func rotas() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, PaginaHTML())
	})
	mux.HandleFunc("/api/health", func(w http.ResponseWriter, r *http.Request) {
		jsonOut(w, map[string]any{"ok": true, "agente": "ara752", "versao": versao, "porta": porta})
	})
	mux.HandleFunc("/api/demo", func(w http.ResponseWriter, r *http.Request) {
		jsonOut(w, LoteDemo())
	})
	mux.HandleFunc("/api/gerar", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "use POST", http.StatusMethodNotAllowed)
			return
		}
		var cfg Config
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&cfg); err != nil {
			http.Error(w, `JSON inválido: {"seed":752,"pessoas":3,"empresas":2,"pedidos":3}`, http.StatusBadRequest)
			return
		}
		jsonOut(w, Gerar(cfg))
	})
	mux.HandleFunc("/api/anonimizar", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "use POST", http.StatusMethodNotAllowed)
			return
		}
		var corpo struct {
			Texto string `json:"texto"`
		}
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&corpo); err != nil {
			http.Error(w, `JSON inválido: {"texto":"..."}`, http.StatusBadRequest)
			return
		}
		jsonOut(w, map[string]any{"texto_anonimizado": AnonimizarTexto(corpo.Texto)})
	})
	return mux
}

func jsonOut(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	_ = enc.Encode(v)
}

func Servir() error {
	fmt.Printf("ARA 752 Gerador de Dados de Teste em http://127.0.0.1:%d (só localhost)\n", porta)
	return http.ListenAndServe(fmt.Sprintf("127.0.0.1:%d", porta), rotas())
}
