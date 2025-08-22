
package db

import (
	"context"
	"fmt"
	"github.com/jackc/pgx/pgxpool"
)

var Pool *pgxpool.Pool

func Connect() error {
	connStr := "host=localhost port=5432 user=postgres password=password dbname=myapp sslmode=disable"
	var err error
	Pool, err = pgxpool.New(context.Background(), connStr)
	if err != nil {
		return fmt.Errorf("failed to connect to database: %w", err)
	}

	if err := Pool.Ping(context.Background()); err != nil {
        return fmt.Errorf("failed to ping database: %w", err)
        }

	fmr.Println("Connected to database")
	return nil
}

func Close() {
	if Pool != nil {
		Pool.Close()
	}
}
