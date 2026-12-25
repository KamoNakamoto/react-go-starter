package db

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Connect позволяет запустить API без PostgreSQL, пока DATABASE_URL пуст.
func Connect(ctx context.Context, url string) (*pgxpool.Pool, error) {
	if url == "" {
		return nil, nil
	}

	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	pool, err := pgxpool.New(ctx, url)
	if err != nil {
		return nil, errors.New("проверь формат DATABASE_URL в backend/.env")
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, errors.New("не удалось подключиться к PostgreSQL, проверь сервер и DATABASE_URL")
	}
	return pool, nil
}
