
package main

import (
	"encoding/json"
	"fmt"
	"os"
)

func langIdx(args []string) int {
	for i, a := range args {
		if a == "--lang" && i+1 < len(args) {
			switch args[i+1] {
			case "pt":
				return 1
			case "es":
				return 2
			}
		}
	}
	return 0
}

func texto(t Texto, li int) string {
	return []string{t.EN, t.PT, t.ES}[li]
}

func mostrar(r Resultado, week int, li int) {
	fmt.Printf("week=%d plan_weeks=%d total_minutes=%d score=%d\n", week, len(r.Plano), r.Total, r.Score)
	fmt.Println(texto(r.Headline, li))
	for _, s := range r.Plano {
		fmt.Printf("- week %d: %d min/day\n", s.Week, s.Minutes)
	}
	for _, i := range r.Items {
		fmt.Println("-", texto(i, li))
	}
}

func main() {
	args := os.Args[1:]
	li := langIdx(args)
	cmd := ""
	if len(args) > 0 {
		cmd = args[0]
	}
	switch cmd {
	case "--version", "version":
		fmt.Println("ara1164 1.0.0")
	case "demo":
		mostrar(demo(), 12, li)
	case "plan":
		if len(args) < 2 {
			fmt.Fprintln(os.Stderr, "usage: plan <file.json>")
			os.Exit(2)
		}
		dados, err := os.ReadFile(args[1])
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(2)
		}
		var e Entrada
		if err := json.Unmarshal(dados, &e); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(2)
		}
		r, err := analisar(e)
		if err != nil {
			fmt.Fprintln(os.Stderr, "error:", err)
			os.Exit(2)
		}
		mostrar(r, int(e.Week), li)
	case "grafico":
		destino := "assets/grafico.svg"
		if len(args) > 1 {
			destino = args[1]
		}
		if err := os.WriteFile(destino, []byte(graficoSVG()), 0o644); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(2)
		}
		fmt.Println("wrote", destino)
	case "serve":
		if err := serve(); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	default:
		fmt.Println("ARA 1164 Pregnancy Plan\nusage: ara1164 demo|plan <file.json>|grafico [path]|serve|--version [--lang en|pt|es]")
	}
}
