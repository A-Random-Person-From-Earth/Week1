package db

import (
    "context"
    "fmt"
    "github.com/jackc/pgx/v5/pgxpool"
    "github.com/A-Random-Person-From-Earth/go-camp/internal/config" 
)

var Pool *pgxpool.Pool

func Connect(cfg config.Config) error {
    connStr := fmt.Sprintf(
        "host=%s port=%d user=%s password=%s dbname=%s sslmode=disable",
        cfg.DBHost, cfg.DBPort, cfg.DBUser, cfg.DBPass, cfg.DBName,
    )
    
    var err error
    Pool, err = pgxpool.New(context.Background(), connStr)
    if err != nil {
        return fmt.Errorf("failed to connect to database: %w", err)
    }
    
    if err := Pool.Ping(context.Background()); err != nil {
        return fmt.Errorf("failed to ping database: %w", err)
    }
    
    fmt.Printf("Connected to database: %s@%s:%d/%s\n", 
        cfg.DBUser, cfg.DBHost, cfg.DBPort, cfg.DBName)
    return nil
}

func Close() {
    if Pool != nil {
        Pool.Close()
    }
}

func Health() error {
    if Pool == nil {
        return fmt.Errorf("database pool is not initialized")
    }
    
    ctx := context.Background()
    if err := Pool.Ping(ctx); err != nil {
        return fmt.Errorf("database ping failed: %w", err)
    }
    
    return nil
}
