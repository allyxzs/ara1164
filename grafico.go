
package main

import "fmt"

func graficoSVG() string {
	barras := []struct {
		rotulo string
		valor  int
	}{{"Week 12", 15}, {"Week 13", 17}, {"Week 14", 18}, {"Week 15", 20},
		{"Week 16", 22}, {"Week 17", 24}, {"Week 18", 27}, {"Week 19", 29}}
	out := "<svg xmlns=\"http://www.w3.org/2000/svg\" viewBox=\"0 0 720 640\">\n" +
		"<rect width=\"720\" height=\"640\" fill=\"#0b0e24\"/>\n" +
		"<text x=\"36\" y=\"52\" fill=\"#7c8cff\" font-family=\"sans-serif\" font-size=\"28\" font-weight=\"700\">ARA 1164 - Pregnancy Plan (demo)</text>\n"
	for i, b := range barras {
		y := 90 + i*64
		w := b.valor * 14
		out += fmt.Sprintf("<text x=\"36\" y=\"%d\" fill=\"#f4f6fb\" font-family=\"sans-serif\" font-size=\"18\">%s</text>\n<rect x=\"150\" y=\"%d\" width=\"%d\" height=\"30\" rx=\"10\" fill=\"#7c8cff\"/>\n<text x=\"%d\" y=\"%d\" fill=\"#b388ff\" font-family=\"sans-serif\" font-size=\"18\">%d min</text>\n",
			y+22, b.rotulo, y, w, 162+w, y+22, b.valor)
	}
	return out + "</svg>\n"
}
