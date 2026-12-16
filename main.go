package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
)

const versao = "1.0.0"
const porta = 7520

func uso() {
	fmt.Print(`ARA 752 — Gerador de Dados de Teste (fábrica de manequins)
Dados brasileiros 100% fictícios e determinísticos para testar sem expor
ninguém. CPF/CNPJ têm dígito verificador válido, mas NÃO são documentos
reais. Nada sai da máquina.

Uso:
  ara752 demo                    lote determinístico de exemplo (seed 752)
  ara752 gerar [arquivo.json]    gera a partir de {"seed":752,"pessoas":3,
                                 "empresas":2,"pedidos":3,"anonimizar":false}
                                 (sem arquivo: lê do stdin)
  ara752 gerar --json arq.json   lote em JSON (scripts/fixtures)
  ara752 anonimizar [arquivo]    mascara CPF/CNPJ/e-mail num texto (ou stdin)
  ara752 grafico [arquivo]       gera assets/grafico.svg (ou stdout)
  ara752 serve                   interface web em http://127.0.0.1:7520
  ara752 --version | --help
`)
}

func lerEntrada(args []string) ([]byte, error) {
	if len(args) > 0 && args[0] != "-" {
		return os.ReadFile(args[0])
	}
	return io.ReadAll(os.Stdin)
}

func main() {
	args := os.Args[1:]
	if len(args) == 0 {
		uso()
		return
	}
	switch args[0] {
	case "--version", "-v":
		fmt.Println("ara752", versao)
	case "--help", "-h", "ajuda":
		uso()
	case "demo":
		fmt.Print(LoteDemo().ResumoTexto())
	case "grafico":
		if len(args) > 1 {
			if err := os.WriteFile(args[1], []byte(GraficoSVG()), 0o644); err != nil {
				fmt.Fprintln(os.Stderr, err)
				os.Exit(1)
			}
		} else {
			fmt.Print(GraficoSVG())
		}
	case "gerar":
		rest := args[1:]
		jsonOut := false
		if len(rest) > 0 && rest[0] == "--json" {
			jsonOut = true
			rest = rest[1:]
		}
		dados, err := lerEntrada(rest)
		if err != nil {
			fmt.Fprintln(os.Stderr, "erro ao ler config:", err)
			os.Exit(1)
		}
		var cfg Config
		if len(dados) > 0 {
			if err := json.Unmarshal(dados, &cfg); err != nil {
				fmt.Fprintln(os.Stderr, "JSON inválido:", err)
				os.Exit(1)
			}
		}
		lote := Gerar(cfg)
		if jsonOut {
			enc := json.NewEncoder(os.Stdout)
			enc.SetIndent("", "  ")
			_ = enc.Encode(lote)
		} else {
			fmt.Print(lote.ResumoTexto())
		}
	case "anonimizar":
		dados, err := lerEntrada(args[1:])
		if err != nil {
			fmt.Fprintln(os.Stderr, "erro ao ler texto:", err)
			os.Exit(1)
		}
		fmt.Print(AnonimizarTexto(string(dados)))
	case "serve":
		if err := Servir(); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	default:
		fmt.Fprintln(os.Stderr, "comando desconhecido:", args[0])
		uso()
		os.Exit(1)
	}
}
