package inventory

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

func (s *Service) GetStock(ctx context.Context, variantID uuid.UUID) (*Stock, error) {
    return s.repo.GetStock(ctx, variantID)
}

// Reserve is the main entry point used by Cart
func (s *Service) Reserve(ctx context.Context, variantID uuid.UUID, qty int, cartID, userID *uuid.UUID) (*Reservation, error) {
    // 15–30 minutes is typical for cart reservations
    return s.repo.Reserve(ctx, variantID, qty, cartID, userID, 20*time.Minute)
}

func (s *Service) Release(ctx context.Context, reservationID uuid.UUID) error {
    return s.repo.Release(ctx, reservationID)
}

func (s *Service) Confirm(ctx context.Context, reservationID uuid.UUID) error {
    return s.repo.Confirm(ctx, reservationID)
}

func (s *Service) ReleaseExpired(ctx context.Context) (int, error) {
    return s.repo.ReleaseExpired(ctx)
}