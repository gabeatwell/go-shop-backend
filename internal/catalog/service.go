package catalog

import (
	"context"
	"time"

	"github.com/google/uuid"
)

type Service struct {
    repo *Repository
}

func NewService(repo *Repository) *Service {
    return &Service{repo: repo}
}

func (s *Service) CreateProduct(ctx context.Context, name, description, slug string) (*Product, error) {
    p := &Product{
        ID:          uuid.New(),
        Name:        name,
        Description: description,
        Slug:        slug,
        Active:      true,
        CreatedAt:   time.Now().UTC(),
        UpdatedAt:   time.Now().UTC(),
    }
    if err := s.repo.CreateProduct(ctx, p); err != nil {
        return nil, err
    }
    return p, nil
}

func (s *Service) GetProduct(ctx context.Context, id uuid.UUID) (*Product, error) {
    return s.repo.GetProductByID(ctx, id)
}