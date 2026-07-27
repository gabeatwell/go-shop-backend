package catalog

import (
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

type Product struct {
    ID          uuid.UUID       `json:"id"`
    Name        string          `json:"name"`
    Description string          `json:"description"`
    Slug        string          `json:"slug"`
    Active      bool            `json:"active"`
    CreatedAt   time.Time       `json:"created_at"`
    UpdatedAt   time.Time       `json:"updated_at"`
}

type Variant struct {
    ID         uuid.UUID       `json:"id"`
    ProductID  uuid.UUID       `json:"product_id"`
    SKU        string          `json:"sku"`
    Price      decimal.Decimal `json:"price"`
    Currency   string          `json:"currency"`
    Attributes map[string]string `json:"attributes"` // size, color...
    Active     bool            `json:"active"`
}