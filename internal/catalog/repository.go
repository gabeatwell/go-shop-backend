package catalog

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository struct {
    db *pgxpool.Pool
}

func NewRepository(db *pgxpool.Pool) *Repository {
    return &Repository{db: db}
}

func (r *Repository) CreateProduct(ctx context.Context, p *Product) error {
    _, err := r.db.Exec(ctx, `
        INSERT INTO products (id, name, description, slug, active, created_at, updated_at)
        VALUES ($1, $2, $3, $4, $5, $6, $7)`,
        p.ID, p.Name, p.Description, p.Slug, p.Active, p.CreatedAt, p.UpdatedAt)
    return err
}

func (r *Repository) GetProductByID(ctx context.Context, id uuid.UUID) (*Product, error) {
    var p Product
    err := r.db.QueryRow(ctx, `
        SELECT id, name, description, slug, active, created_at, updated_at
        FROM products WHERE id = $1`, id).
        Scan(&p.ID, &p.Name, &p.Description, &p.Slug, &p.Active, &p.CreatedAt, &p.UpdatedAt)
    if err != nil {
        return nil, err
    }
    return &p, nil
}

// Add ListProducts, CreateVariant, etc.