package main

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
)

type Stats struct {
	Status  string `json:"status"`
	Version string `json:"version"`
}

func main() {
	addr := os.Getenv("HTTP_ADDR")
	if addr == "" {
		addr = ":8080"
	}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", health)
	log.Fatal(http.ListenAndServe(addr, mux))
}

func health(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	s := Stats{Status: "ok", Version: "dev"}
	if err := json.NewEncoder(w).Encode(s); err != nil {
		log.Printf("healthz: encode: %v", err)
	}
}
