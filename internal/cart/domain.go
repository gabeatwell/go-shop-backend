package cart

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

type Cart struct {
    ID        uuid.UUID   `json:"id"`
    UserID    *uuid.UUID  `json:"user_id,omitempty"` // nil = guest
    Items     []CartItem  `json:"items"`
    CreatedAt time.Time   `json:"created_at"`
    UpdatedAt time.Time   `json:"updated_at"`
}

type CartItem struct {
    VariantID     uuid.UUID       `json:"variant_id"`
    Quantity      int             `json:"quantity"`
    UnitPrice     decimal.Decimal `json:"unit_price"`
    ReservationID *uuid.UUID      `json:"reservation_id,omitempty"`
}

type Repository interface {
    AddItem(ctx context.Context, cartID uuid.UUID, item CartItem) error
    GetItem(ctx context.Context, cartID uuid.UUID, variantID uuid.UUID) (CartItem, error)
    GetItems(ctx context.Context, cartID uuid.UUID) ([]CartItem, error)
    RemoveItem(ctx context.Context, cartID uuid.UUID, variantID uuid.UUID) error
    Clear(ctx context.Context, cartID uuid.UUID) error
    Get(ctx context.Context, cartID uuid.UUID) (*Cart, error)
}