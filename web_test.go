package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHealthEDemo(t *testing.T) {
	srv := httptest.NewServer(rotas())
	defer srv.Close()
	resp, err := http.Get(srv.URL + "/api/health")
	if err != nil || resp.StatusCode != 200 {
		t.Fatalf("health: %v %v", resp, err)
	}
	var h map[string]any
	_ = json.NewDecoder(resp.Body).Decode(&h)
	if h["ok"] != true || h["agente"] != "ara752" || h["porta"] != float64(7520) {
		t.Fatalf("health inesperado: %v", h)
	}
	resp, _ = http.Get(srv.URL + "/api/demo")
	var lote Lote
	_ = json.NewDecoder(resp.Body).Decode(&lote)
	if len(lote.Pessoas) != 3 || !ValidarCPF(lote.Pessoas[0].CPF) {
		t.Fatalf("demo via API: %+v", lote.Pessoas)
	}
	resp, _ = http.Get(srv.URL + "/")
	if resp.StatusCode != 200 {
		t.Fatalf("página: %d", resp.StatusCode)
	}
	buf := make([]byte, 65536)
	n, _ := resp.Body.Read(buf)
	pagina := string(buf[:n])
	for _, trecho := range []string{"Fábrica de", "FICTÍCIO", "esteira", "7520"} {
		if !strings.Contains(pagina, trecho) {
			t.Errorf("página sem %q", trecho)
		}
	}
}

func TestGerarEAnonimizarViaAPI(t *testing.T) {
	srv := httptest.NewServer(rotas())
	defer srv.Close()
	resp, err := http.Post(srv.URL+"/api/gerar", "application/json",
		strings.NewReader(`{"seed":7,"pessoas":2,"empresas":1,"pedidos":2,"anonimizar":true}`))
	if err != nil || resp.StatusCode != 200 {
		t.Fatalf("gerar: %v %v", resp, err)
	}
	var lote Lote
	_ = json.NewDecoder(resp.Body).Decode(&lote)
	if len(lote.Pessoas) != 2 || !lote.Anonimizado || !strings.HasPrefix(lote.Pessoas[0].CPF, "***") {
		t.Fatalf("lote via API: %+v", lote)
	}
	cpfDemo := LoteDemo().Pessoas[0].CPF
	resp, err = http.Post(srv.URL+"/api/anonimizar", "application/json",
		strings.NewReader(`{"texto":"cpf `+cpfDemo+` e ana@exemplo.com.br"}`))
	if err != nil || resp.StatusCode != 200 {
		t.Fatalf("anonimizar: %v %v", resp, err)
	}
	var saida map[string]string
	_ = json.NewDecoder(resp.Body).Decode(&saida)
	if strings.Contains(saida["texto_anonimizado"], cpfDemo) {
		t.Fatalf("anonimizar vazou: %v", saida)
	}
	resp, _ = http.Get(srv.URL + "/api/gerar")
	if resp.StatusCode != http.StatusMethodNotAllowed {
		t.Fatalf("GET /api/gerar devia ser 405, foi %d", resp.StatusCode)
	}
}
