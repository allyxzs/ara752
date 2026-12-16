package main

import (
	"fmt"
	"sort"
	"strings"
)

// GraficoSVG: produção da fábrica — manequins (pessoas fictícias) por UF
// num lote grande de referência (seed 752, 240 pessoas). Determinístico.
func GraficoSVG() string {
	lote := Gerar(Config{Seed: 752, Pessoas: 240})
	porUF := map[string]int{}
	for _, p := range lote.Pessoas {
		porUF[p.UF]++
	}
	ufs := make([]string, 0, len(porUF))
	maximo := 0
	for uf, n := range porUF {
		ufs = append(ufs, uf)
		if n > maximo {
			maximo = n
		}
	}
	sort.Slice(ufs, func(i, j int) bool {
		if porUF[ufs[i]] != porUF[ufs[j]] {
			return porUF[ufs[i]] > porUF[ufs[j]]
		}
		return ufs[i] < ufs[j]
	})
	var b strings.Builder
	altura := 86 + len(ufs)*30
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" width="720" height="%d" viewBox="0 0 720 %d">`+"\n", altura, altura)
	b.WriteString(`<rect width="720" height="100%" fill="#e8e2d4"/>` + "\n")
	fmt.Fprintf(&b, `<text x="24" y="34" font-family="monospace" font-size="19" font-weight="bold" fill="#263238">ARA 752 — manequins saídos da esteira por UF</text>`+"\n")
	fmt.Fprintf(&b, `<text x="24" y="56" font-family="monospace" font-size="13" fill="#5d6d66">lote de referência: seed 752 · 240 pessoas fictícias · referência %s</text>`+"\n", DataReferencia)
	for i, uf := range ufs {
		y := 74 + i*30
		largura := 0
		if maximo > 0 {
			largura = porUF[uf] * 460 / maximo
		}
		fmt.Fprintf(&b, `<text x="24" y="%d" font-family="monospace" font-size="14" fill="#263238">%s</text>`+"\n", y+15, uf)
		// Barra como trecho de esteira: trilho escuro + roletes claros.
		fmt.Fprintf(&b, `<rect x="70" y="%d" width="%d" height="19" fill="#37474f"/>`+"\n", y, largura)
		for x := 78; x < 70+largura-4; x += 18 {
			fmt.Fprintf(&b, `<circle cx="%d" cy="%d" r="3" fill="#f2c230"/>`+"\n", x, y+9)
		}
		fmt.Fprintf(&b, `<text x="%d" y="%d" font-family="monospace" font-size="13" fill="#263238">%d</text>`+"\n", 78+largura, y+15, porUF[uf])
	}
	b.WriteString("</svg>\n")
	return b.String()
}
