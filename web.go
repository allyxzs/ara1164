
package main

import (
	"encoding/json"
	"fmt"
	"net/http"
)

const porta = 11640

func serve() error {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, paginaHTML)
	})
	mux.HandleFunc("/api/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"ok":true,"agente":"ara1164","porta":11640}`)
	})
	mux.HandleFunc("/api/demo", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(demo())
	})
	mux.HandleFunc("/api/plan", func(w http.ResponseWriter, r *http.Request) {
		var e Entrada
		if err := json.NewDecoder(r.Body).Decode(&e); err != nil {
			http.Error(w, `{"error":"invalid json"}`, http.StatusBadRequest)
			return
		}
		res, err := analisar(e)
		if err != nil {
			http.Error(w, fmt.Sprintf(`{"error":%q}`, err.Error()), http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(res)
	})
	fmt.Printf("ARA 1164 at http://127.0.0.1:%d/\n", porta)
	return http.ListenAndServe(fmt.Sprintf("127.0.0.1:%d", porta), mux)
}
