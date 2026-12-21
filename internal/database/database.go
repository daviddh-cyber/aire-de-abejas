// Package database abre la conexion a PostgreSQL y aplica las migraciones pendientes
package database

import (
	"context"
	"database/sql"
	"fmt"
	"io/fs"
	"log"
	"sort"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib" // registra el driver "pgx" para database/sql
)

// Open se conecta a la base y comprueba que responda
func Open(ctx context.Context, databaseURL string) (*sql.DB, error) {
	db, err := sql.Open("pgx", databaseURL)
	if err != nil {
		return nil, fmt.Errorf("abrir la base: %w", err)
	}
	// sql.Open no se conecta: el Ping es el que confirma que la base responde
	pingCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	if err := db.PingContext(pingCtx); err != nil {
		db.Close()
		return nil, fmt.Errorf("conectar a la base (¿está levantada? `make dev` la levanta): %w", err)
	}
	return db, nil
}

// Migrate aplica en orden por nombre los .sql de migrations que todavia no se aplicaron.
// Cada migracion corre en una transaccion: si falla, la base queda como estaba
func Migrate(ctx context.Context, db *sql.DB, migrations fs.FS) error {
	_, err := db.ExecContext(ctx, `CREATE TABLE IF NOT EXISTS schema_migrations (
		version text PRIMARY KEY,
		applied_at timestamptz NOT NULL DEFAULT now()
	)`)
	if err != nil {
		return fmt.Errorf("crear schema_migrations: %w", err)
	}

	names, err := fs.Glob(migrations, "*.sql")
	if err != nil {
		return err
	}
	sort.Strings(names)

	for _, name := range names {
		var applied bool
		err := db.QueryRowContext(ctx,
			"SELECT EXISTS (SELECT 1 FROM schema_migrations WHERE version = $1)", name).Scan(&applied)
		if err != nil {
			return fmt.Errorf("revisar la migración %s: %w", name, err)
		}
		if applied {
			continue
		}
		if err := apply(ctx, db, migrations, name); err != nil {
			return fmt.Errorf("aplicar la migración %s: %w", name, err)
		}
		log.Printf("Migración aplicada: %s", name)
	}
	return nil
}

func apply(ctx context.Context, db *sql.DB, migrations fs.FS, name string) error {
	content, err := fs.ReadFile(migrations, name)
	if err != nil {
		return err
	}

	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	// si algo falla antes del Commit, Rollback deshace todo; despues del Commit no hace nada
	defer tx.Rollback()

	// sin argumentos, pgx manda el texto tal cual (protocolo simple), asi que acepta varias sentencias
	if _, err := tx.ExecContext(ctx, string(content)); err != nil {
		return err
	}
	if _, err := tx.ExecContext(ctx, "INSERT INTO schema_migrations (version) VALUES ($1)", name); err != nil {
		return err
	}
	return tx.Commit()
}
