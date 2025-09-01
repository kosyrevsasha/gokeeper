package storage

import (
	"context"
	"github.com/jackc/pgx/v5/pgxpool"
	"os"
)

// Connect opens a pgx connection pool using the provided DSN.
func Connect() (*pgxpool.Pool, error) {
	dsn := os.Getenv("PG_DSN")
	return pgxpool.New(context.Background(), dsn)
}
