package database

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/abdqadirmasuba/elitefixers-go/config"
	"github.com/abdqadirmasuba/elitefixers-go/db/sqlc"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Database struct {
	Pool *pgxpool.Pool
	*sqlc.Queries
}

func NewDatabase(cfg *config.Config) (*Database, error) {
	connStr := cfg.GetDBConnectionString()

	poolConfig, err := pgxpool.ParseConfig(connStr)
	if err != nil {
		return nil, fmt.Errorf("unable to parse connection string: %w", err)
	}

	// Connection pool settings
	poolConfig.MaxConns = 25
	poolConfig.MinConns = 5
	poolConfig.MaxConnLifetime = time.Hour
	poolConfig.MaxConnIdleTime = 30 * time.Minute

	pool, err := pgxpool.NewWithConfig(context.Background(), poolConfig)
	if err != nil {
		return nil, fmt.Errorf("unable to create connection pool: %w", err)
	}

	// Test connection
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := pool.Ping(ctx); err != nil {
		return nil, fmt.Errorf("unable to ping database: %w", err)
	}

	log.Println("✅ Database connection established successfully")

	// Initialize queries with the connection pool
	queries := sqlc.New(pool)

	return &Database{
		Pool:    pool,
		Queries: queries,
	}, nil
}

func (db *Database) Close() {
	if db.Pool != nil {
		db.Pool.Close()
	}
}
