package database

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

func NewPool(ctx context.Context, url string) (*pgxpool.Pool, error) {
    cfg, err := pgxpool.ParseConfig(url)
    if err != nil {
        return nil, err
    }
    // Tune pool size for production
    cfg.MaxConns = 20
    return pgxpool.NewWithConfig(ctx, cfg)
}