package db

import (
	"context"
	"main/internal/config"

	"github.com/jackc/pgx/v5/pgxpool"
)

func NewPostgres() *pgxpool.Pool {
	pool, err := pgxpool.New(context.Background(), config.Load().DBUrl)
	if err != nil {
		panic(err)
	}
	return pool
}
