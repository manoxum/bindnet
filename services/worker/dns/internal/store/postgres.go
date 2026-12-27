// Package store concentra o acesso ao Postgres do dns-provider: ligacao e
// configuracao operacional aqui; registos DNS locais (offset de loopback por
// hostname) em records, malha e identidade do no em mesh, bloqueio de
// conteudo em content. O schema e criado pelo services/migration antes deste
// servico subir.
package store

import (
	"database/sql"
	"fmt"

	_ "github.com/jackc/pgx/v5/stdlib"

	"bindnet/dns-provider/internal/config"
)

// OpenPostgres segue o mesmo padrao de services/backend/db.go.
func OpenPostgres() (*sql.DB, error) {
	dsn := fmt.Sprintf(
		"postgres://%s:%s@%s:%s/%s?sslmode=disable",
		config.Getenv("POSTGRES_USER", "bindnet"),
		config.Getenv("POSTGRES_PASSWORD", ""),
		config.Getenv("POSTGRES_HOST", "postgres"),
		config.Getenv("POSTGRES_PORT", "5432"),
		config.Getenv("POSTGRES_DB", "bindnet"),
	)
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		return nil, err
	}
	if err := db.Ping(); err != nil {
		return nil, err
	}
	return db, nil
}
