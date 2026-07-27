package order

import (
	"context"

	"github.com/gabeatwell/shop-backend/internal/cart"
	"github.com/google/uuid"
)

type inventoryService interface {
    Confirm(ctx context.Context, reservationID uuid.UUID) error
}

type cartService interface {
    Get(ctx context.Context, cartID uuid.UUID) (*cart.Cart, error)
    Clear(ctx context.Context, cartID uuid.UUID) error
}