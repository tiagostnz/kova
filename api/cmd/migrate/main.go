// Roda as migrations do banco.
//
//	go run ./cmd/migrate          # aplica tudo que falta (up)
//	go run ./cmd/migrate status   # mostra o que já foi aplicado
//	go run ./cmd/migrate down     # desfaz a última
package main

import (
	"context"
	"log"
	"os"

	"financas/api/internal/db"
)

func main() {
	command := "up"
	var args []string
	if len(os.Args) > 1 {
		command = os.Args[1]
		args = os.Args[2:]
	}

	ctx := context.Background()
	conn, err := db.Open(ctx, db.URL())
	if err != nil {
		log.Fatal(err)
	}
	defer conn.Close()

	if err := db.Migrate(ctx, conn, command, args...); err != nil {
		log.Fatalf("migrate %s: %v", command, err)
	}
}
