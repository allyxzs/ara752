package main

import (
	"encoding/json"
	"os"
	"reflect"
	"strings"
	"testing"
)

// dvCPFIndependente recalcula o dígito por outra formulação (11 - soma%11),
// para o teste não ser só o código conferindo a si mesmo.
func dvIndependente(d []int, pesoInicial int) int {
	soma := 0
	for i, v := range d {
		soma += v * (pesoInicial - i)
	}
	dv := 11 - soma%11
	if dv >= 10 {
		return 0
	}
	return dv
}

func TestDeterminismoPorSeed(t *testing.T) {
	a := Gerar(Config{Seed: 752, Pessoas: 10, Empresas: 5, Pedidos: 7})
	b := Gerar(Config{Seed: 752, Pessoas: 10, Empresas: 5, Pedidos: 7})
	if !reflect.DeepEqual(a, b) {
		t.Fatal("mesma seed gerou lotes diferentes")
	}
	c := Gerar(Config{Seed: 753, Pessoas: 10, Empresas: 5, Pedidos: 7})
	if reflect.DeepEqual(a.Pessoas, c.Pessoas) {
		t.Fatal("seeds diferentes geraram as mesmas pessoas")
	}
	ja, _ := json.Marshal(a)
	jb, _ := json.Marshal(b)
	if string(ja) != string(jb) {
		t.Fatal("JSON não é byte a byte determinístico")
	}
}

func TestCPFeCNPJValidos(t *testing.T) {
	lote := Gerar(Config{Seed: 42, Pessoas: 200, Empresas: 200})
	for _, p := range lote.Pessoas {
		if !ValidarCPF(p.CPF) {
			t.Fatalf("CPF fictício inválido: %s", p.CPF)
		}
		d := soDigitos(p.CPF)
		if dvIndependente(d[:9], 10) != d[9] || dvIndependente(d[:10], 11) != d[10] {
			t.Fatalf("DV do CPF não confere pela fórmula independente: %s", p.CPF)
		}
		if !strings.HasSuffix(p.Email, "@exemplo.com.br") {
			t.Fatalf("e-mail fora do domínio fictício: %s", p.Email)
		}
	}
	for _, e := range lote.Empresas {
		if !ValidarCNPJ(e.CNPJ) {
			t.Fatalf("CNPJ fictício inválido: %s", e.CNPJ)
		}
	}
	if ValidarCPF("111.111.111-11") || ValidarCPF("123.456.789-00") || ValidarCNPJ("11.111.111/1111-11") {
		t.Fatal("validador aceitou documento inválido conhecido")
	}
}

func TestPedidosCoerentes(t *testing.T) {
	lote := LoteDemo()
	if len(lote.Pessoas) != 3 || len(lote.Empresas) != 2 || len(lote.Pedidos) != 3 {
		t.Fatalf("demo: %d/%d/%d", len(lote.Pessoas), len(lote.Empresas), len(lote.Pedidos))
	}
	nomes := map[string]bool{}
	for _, p := range lote.Pessoas {
		nomes[p.Nome] = true
	}
	for i, ped := range lote.Pedidos {
		if !nomes[ped.Cliente] {
			t.Errorf("pedido %d com cliente fora do lote: %s", i, ped.Cliente)
		}
		if ped.Valor != FormatarBRL(ped.ValorCent) || ped.Quantidade < 1 {
			t.Errorf("pedido incoerente: %+v", ped)
		}
	}
	if FormatarBRL(123456) != "R$ 1.234,56" || FormatarBRL(5990) != "R$ 59,90" {
		t.Fatal("FormatarBRL errado")
	}
}

func TestAnonimizacao(t *testing.T) {
	lote := Gerar(Config{Seed: 752, Pessoas: 3, Empresas: 2, Pedidos: 3, Anonimizar: true})
	original := LoteDemo()
	if !lote.Anonimizado {
		t.Fatal("lote devia estar marcado como anonimizado")
	}
	for i, p := range lote.Pessoas {
		if strings.Contains(p.Nome, strings.Fields(original.Pessoas[i].Nome)[0]) && len(strings.Fields(original.Pessoas[i].Nome)[0]) > 2 {
			t.Errorf("nome vazou: %q vs %q", p.Nome, original.Pessoas[i].Nome)
		}
		if !strings.HasPrefix(p.CPF, "***.***.***-") || ValidarCPF(p.CPF) {
			t.Errorf("CPF mal mascarado: %s", p.CPF)
		}
		if !strings.Contains(p.Email, "***@") || !strings.HasPrefix(p.Telefone, "(**)") {
			t.Errorf("contato mal mascarado: %s %s", p.Email, p.Telefone)
		}
		if p.Cidade != original.Pessoas[i].Cidade {
			t.Errorf("cidade devia ficar para estatística")
		}
	}
	for _, e := range lote.Empresas {
		if !strings.HasPrefix(e.CNPJ, "**.***.***/****-") {
			t.Errorf("CNPJ mal mascarado: %s", e.CNPJ)
		}
	}
	texto := "cliente " + original.Pessoas[0].CPF + " empresa " + original.Empresas[0].CNPJ +
		" contato " + original.Pessoas[0].Email
	limpo := AnonimizarTexto(texto)
	if strings.Contains(limpo, original.Pessoas[0].CPF) ||
		strings.Contains(limpo, original.Empresas[0].CNPJ) ||
		strings.Contains(limpo, original.Pessoas[0].Email) {
		t.Fatalf("AnonimizarTexto vazou: %s", limpo)
	}
}

func TestLimitesEExemplo(t *testing.T) {
	lote := Gerar(Config{Seed: 1, Pessoas: 99999, Empresas: -5})
	if len(lote.Pessoas) != 500 || len(lote.Empresas) != 0 {
		t.Fatalf("limites: %d pessoas, %d empresas", len(lote.Pessoas), len(lote.Empresas))
	}
	b, err := os.ReadFile("exemplo/pedido.json")
	if err != nil {
		t.Fatal(err)
	}
	var cfg Config
	if err := json.Unmarshal(b, &cfg); err != nil {
		t.Fatal(err)
	}
	if cfg != ConfigDemo {
		t.Fatalf("exemplo/pedido.json difere da demo: %+v", cfg)
	}
}

func TestGraficoDeterministico(t *testing.T) {
	if GraficoSVG() != GraficoSVG() || !strings.Contains(GraficoSVG(), "manequins") {
		t.Fatal("gráfico não determinístico")
	}
	b, err := os.ReadFile("assets/grafico.svg")
	if err != nil {
		t.Fatal(err)
	}
	if string(b) != GraficoSVG() {
		t.Fatal("assets/grafico.svg difere do gerado")
	}
}
