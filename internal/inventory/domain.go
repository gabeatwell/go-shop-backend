package inventory

import (
	"time"

	"github.com/google/uuid"
)

type Stock struct {
    VariantID uuid.UUID `json:"variant_id"`
    Available int       `json:"available"`
    Reserved  int       `json:"reserved"`
}

type Reservation struct {
    ID        uuid.UUID `json:"id"`
    VariantID uuid.UUID `json:"variant_id"`
    Quantity  int       `json:"quantity"`
    CartID    *uuid.UUID
    UserID    *uuid.UUID
    Status    string    `json:"status"`
    ExpiresAt time.Time `json:"expires_at"`
    CreatedAt time.Time `json:"created_at"`
}