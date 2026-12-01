// Ponto de entrada da API.
package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"time"
	_ "time/tzdata" // embute os fusos no binário (o Windows não tem a base do Go)

	"github.com/jackc/pgx/v5/pgxpool"

	"financas/api/internal/db"
	"financas/api/internal/httpapi"
)

func main() {
	// Quem chama a API é o servidor do Next, não o navegador: por padrão só aceita
	// conexão desta máquina. Porta 4000 porque a 8080 costuma estar ocupada (no PC de dev, pelo Steam).
	addr := os.Getenv("ADDR")
	if addr == "" {
		addr = "localhost:4000"
	}

	// Segredo dividido com o Next pra assinar o token de quem está logado (auth.go).
	// Gere com: openssl rand -base64 48
	secret := []byte(os.Getenv("KOVA_API_SECRET"))
	if len(secret) < httpapi.MinSecretLen {
		log.Fatalf("defina KOVA_API_SECRET com pelo menos %d caracteres", httpapi.MinSecretLen)
	}

	loc, err := time.LoadLocation("America/Sao_Paulo")
	if err != nil {
		log.Fatal(err)
	}

	ctx := context.Background()
	pool, err := pgxpool.New(ctx, db.URL())
	if err != nil {
		log.Fatal(err)
	}
	defer pool.Close()
	if err := pool.Ping(ctx); err != nil {
		log.Fatalf("banco não respondeu: %v", err)
	}

	srv := &http.Server{
		Addr:              addr,
		Handler:           httpapi.New(pool, loc, secret).Routes(),
		ReadHeaderTimeout: 5 * time.Second,
	}
	log.Printf("API ouvindo em http://%s", addr)
	log.Fatal(srv.ListenAndServe())
}
