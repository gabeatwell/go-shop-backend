package cart

import (
	"context"

	"github.com/google/uuid"
)

type Service struct {
    repo   Repository       // your cart repo (Redis or Postgres)
    invSvc  inventoryService
}

func NewService(repo Repository, inv inventoryService) *Service {
    return &Service{repo: repo, invSvc: inv}
}

func (s *Service) AddItem(ctx context.Context, cartID, variantID uuid.UUID, qty int, userID *uuid.UUID) error {
    // 1. Optionally check current price from catalog service here

    // 2. Reserve stock
    res, err := s.invSvc.Reserve(ctx, variantID, qty, &cartID, userID)
    if err != nil {
        return err
    }

    // 3. Add to cart (store reservation ID)
    item := CartItem{
        VariantID:     variantID,
        Quantity:      qty,
        ReservationID: &res.ID,
        // UnitPrice: ...
    }
    return s.repo.AddItem(ctx, cartID, item)
}

func (s *Service) RemoveItem(ctx context.Context, cartID, variantID uuid.UUID) error {
    item, err := s.repo.GetItem(ctx, cartID, variantID)
    if err != nil {
        return err
    }

    // Release the reservation
    if item.ReservationID != nil {
        _ = s.invSvc.Release(ctx, *item.ReservationID)
    }

    return s.repo.RemoveItem(ctx, cartID, variantID)
}

func (s *Service) Clear(ctx context.Context, cartID uuid.UUID) error {
    items, err := s.repo.GetItems(ctx, cartID)
    if err != nil {
        return err
    }
    for _, item := range items {
        if item.ReservationID != nil {
            _ = s.invSvc.Release(ctx, *item.ReservationID)
        }
    }
    return s.repo.Clear(ctx, cartID)
}

func (s *Service) Get(ctx context.Context, cartID uuid.UUID) (*Cart, error) {
    return s.repo.Get(ctx, cartID)
}