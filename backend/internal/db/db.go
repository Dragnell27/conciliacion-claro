// Package db abre el pool de Postgres y aplica las migraciones.
package db

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/pgx/v5"
	"github.com/golang-migrate/migrate/v4/source/iofs"
	"github.com/jackc/pgx/v5/pgxpool"

	"conciliacion-claro/backend/migrations"
)

// Open crea el pool y comprueba que la base responde.
func Open(ctx context.Context, url string) (*pgxpool.Pool, error) {
	pool, err := pgxpool.New(ctx, url)
	if err != nil {
		return nil, fmt.Errorf("abrir pool: %w", err)
	}
	pingCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	if err := pool.Ping(pingCtx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("conectar a la base: %w", err)
	}
	return pool, nil
}

// Migrate aplica las migraciones pendientes. No falla si ya está al día.
func Migrate(url string) error {
	src, err := iofs.New(migrations.FS, ".")
	if err != nil {
		return fmt.Errorf("leer migraciones: %w", err)
	}
	// El driver pgx/v5 de golang-migrate se registra con el esquema "pgx5".
	rest, ok := strings.CutPrefix(url, "postgresql://")
	if !ok {
		rest, ok = strings.CutPrefix(url, "postgres://")
	}
	if !ok {
		return errors.New("DATABASE_URL debe empezar por postgres:// o postgresql://")
	}
	m, err := migrate.NewWithSourceInstance("iofs", src, "pgx5://"+rest)
	if err != nil {
		return fmt.Errorf("preparar migraciones: %w", err)
	}
	defer m.Close()
	if err := m.Up(); err != nil && !errors.Is(err, migrate.ErrNoChange) {
		return fmt.Errorf("aplicar migraciones: %w", err)
	}
	return nil
}
