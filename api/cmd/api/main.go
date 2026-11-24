// Ponto de entrada da API.
// Por enquanto só sobe um servidor HTTP com /health, pra provar que o back roda.
package main

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
)

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	mux := http.NewServeMux()

	// Rota de saúde: usada por Docker, deploy e monitoramento pra saber se a API está viva.
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
	})

	log.Printf("API ouvindo em :%s", port)
	log.Fatal(http.ListenAndServe(":"+port, mux))
}
