// Package db concentra a conexão com o Postgres e as migrations.
package db

import (
	"context"
	"database/sql"
	"fmt"
	"os"

	_ "github.com/jackc/pgx/v5/stdlib" // registra o driver "pgx" no database/sql
	"github.com/pressly/goose/v3"

	"financas/api/migrations"
)

// Banco local do docker-compose. Só é usado quando DATABASE_URL não está definida.
const localDevURL = "postgres://financas:financas_dev@localhost:5432/financas?sslmode=disable"

// URL devolve a DATABASE_URL do ambiente ou, na falta dela, o banco local de dev.
func URL() string {
	if u := os.Getenv("DATABASE_URL"); u != "" {
		return u
	}
	return localDevURL
}

// Open abre a conexão e confere que o banco responde.
func Open(ctx context.Context, url string) (*sql.DB, error) {
	conn, err := sql.Open("pgx", url)
	if err != nil {
		return nil, fmt.Errorf("abrir conexão: %w", err)
	}
	if err := conn.PingContext(ctx); err != nil {
		conn.Close()
		return nil, fmt.Errorf("banco não respondeu: %w", err)
	}
	return conn, nil
}

// Migrate roda um comando do goose ("up", "down", "status", ...) com as
// migrations embutidas no binário.
func Migrate(ctx context.Context, conn *sql.DB, command string, args ...string) error {
	goose.SetBaseFS(migrations.FS)
	if err := goose.SetDialect("postgres"); err != nil {
		return err
	}
	return goose.RunContext(ctx, command, conn, ".", args...)
}
