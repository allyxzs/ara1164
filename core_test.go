
package main

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
)

func TestDemo(t *testing.T) {
	r := demo()
	if r.Score != 55 || r.Total != 860 || len(r.Plano) != 8 {
		t.Fatalf("demo inesperada: %+v", r)
	}
	if r.Plano[0].Minutes != 15 || r.Plano[7].Minutes != 29 {
		t.Fatalf("plano inesperado: %+v", r.Plano)
	}
}
func TestTetoEParada(t *testing.T) {
	r, err := analisar(Entrada{Week: 40, Minutes: 44, WeeksAhead: 10})
	if err != nil || len(r.Plano) != 3 {
		t.Fatalf("deveria parar na semana 42: %+v %v", r.Plano, err)
	}
	for _, s := range r.Plano {
		if s.Minutes > 45 {
			t.Fatalf("teto estourado: %+v", s)
		}
	}
}
func TestValida(t *testing.T) {
	for _, e := range []Entrada{{0, 15, 8}, {12, 2, 8}, {12, 15, 99}} {
		if _, err := analisar(e); err == nil {
			t.Fatalf("deveria falhar: %+v", e)
		}
	}
}
func TestTrilinguePagina(t *testing.T) {
	for _, trecho := range []string{"localStorage", "ara1164-lang", `data-lang="en"`, `data-lang="pt"`, `data-lang="es"`,
		"Pregnancy Plan", "Plano de Gestantes", "Plan para Embarazadas"} {
		if !strings.Contains(paginaHTML, trecho) {
			t.Fatalf("faltando %s", trecho)
		}
	}
	inicio := strings.Index(paginaHTML, `<script id="i18n" type="application/json">`)
	fim := strings.Index(paginaHTML[inicio:], "</script>")
	var dict map[string]map[string]string
	if err := json.Unmarshal([]byte(paginaHTML[inicio+len(`<script id="i18n" type="application/json">`):inicio+fim]), &dict); err != nil {
		t.Fatal(err)
	}
	if len(dict["en"]) == 0 || len(dict["en"]) != len(dict["pt"]) || len(dict["en"]) != len(dict["es"]) {
		t.Fatalf("chaves divergem: %d %d %d", len(dict["en"]), len(dict["pt"]), len(dict["es"]))
	}
	for k := range dict["en"] {
		if _, ok := dict["pt"][k]; !ok {
			t.Fatalf("pt sem %s", k)
		}
		if _, ok := dict["es"][k]; !ok {
			t.Fatalf("es sem %s", k)
		}
	}
}
func TestReadmes(t *testing.T) {
	en, _ := os.ReadFile("README.md")
	if !strings.Contains(string(en), "README.pt-BR.md") || !strings.Contains(string(en), "README.es.md") {
		t.Fatal("README EN sem links")
	}
	pt, _ := os.ReadFile("README.pt-BR.md")
	es, _ := os.ReadFile("README.es.md")
	if !strings.Contains(string(pt), "profissional de saúde") || !strings.Contains(string(es), "profesional de salud") {
		t.Fatal("ressalva ausente")
	}
}
func TestGrafico(t *testing.T) {
	if graficoSVG() != graficoSVG() || !strings.Contains(graficoSVG(), "Week 19") {
		t.Fatal("grafico")
	}
}
