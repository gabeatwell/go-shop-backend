package cart

import (
	"context"

	"github.com/gabeatwell/shop-backend/internal/inventory"
	"github.com/google/uuid"
)

type inventoryService interface {
    Reserve(ctx context.Context, variantID uuid.UUID, qty int, cartID, userID *uuid.UUID) (*inventory.Reservation, error)
    Release(ctx context.Context, reservationID uuid.UUID) error
}