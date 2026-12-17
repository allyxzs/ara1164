
package main

import (
	"fmt"
	"math"
)

type Entrada struct {
	Week       float64 `json:"week"`
	Minutes    float64 `json:"minutes"`
	WeeksAhead float64 `json:"weeksAhead"`
}

type Semana struct {
	Week    int `json:"week"`
	Minutes int `json:"minutes"`
}

type Texto struct {
	EN string `json:"en"`
	PT string `json:"pt"`
	ES string `json:"es"`
}

type Resultado struct {
	Score    int            `json:"score"`
	Headline Texto          `json:"headline"`
	Items    []Texto        `json:"items"`
	Metrics  map[string]any `json:"metrics"`
	Plano    []Semana       `json:"plan"`
	Total    int            `json:"total_minutes"`
}

func analisar(e Entrada) (Resultado, error) {
	if e.Week < 1 || e.Week > 42 {
		return Resultado{}, fmt.Errorf("week must be 1-42")
	}
	if e.Minutes < 5 || e.Minutes > 60 {
		return Resultado{}, fmt.Errorf("minutes must be 5-60")
	}
	if e.WeeksAhead < 1 || e.WeeksAhead > 20 {
		return Resultado{}, fmt.Errorf("weeksAhead must be 1-20")
	}
	var plano []Semana
	total := 0
	for i := 0; i < int(e.WeeksAhead); i++ {
		semana := int(e.Week) + i
		if semana > 42 {
			break
		}
		mins := int(math.Round(e.Minutes * math.Pow(1.10, float64(i))))
		if mins > 45 {
			mins = 45
		}
		plano = append(plano, Semana{Week: semana, Minutes: mins})
		total += mins * 5
	}
	score := int(math.Round(math.Min(100, e.Minutes/30*70+e.WeeksAhead/12*30)))
	headline := Texto{"A gentle constellation of weeks", "Uma constelação gentil de semanas", "Una constelación amable de semanas"}
	if score >= 75 {
		headline = Texto{"A bright, steady plan", "Um plano firme e luminoso", "Un plan firme y luminoso"}
	} else if score < 40 {
		headline = Texto{"Start with one small star", "Comece com uma pequena estrela", "Empieza con una pequeña estrella"}
	}
	items := []Texto{
		{"Grow at most 10% a week and rest on two days.", "Cresça no máximo 10% por semana e descanse dois dias.", "Crece como máximo 10% por semana y descansa dos días."},
		{"Anchor each week to appointments and rest, not only activity.", "Ancore cada semana em consultas e descanso, não só em atividade.", "Ancla cada semana en citas y descanso, no solo en actividad."},
		{"If pain or unusual symptoms appear, pause and seek your health professional.", "Se surgirem dor ou sintomas incomuns, pause e procure seu profissional de saúde.", "Si aparecen dolor o síntomas inusuales, pausa y busca a tu profesional de salud."},
	}
	return Resultado{Score: score, Headline: headline, Items: items, Plano: plano, Total: total,
		Metrics: map[string]any{"start_week": int(e.Week), "plan_weeks": len(plano), "total_minutes": total}}, nil
}

func demo() Resultado {
	r, _ := analisar(Entrada{Week: 12, Minutes: 15, WeeksAhead: 8})
	return r
}
