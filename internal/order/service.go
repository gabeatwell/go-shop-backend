package order

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

type Service struct {
    repo      *Repository
    invSvc    inventoryService
    cartSvc   cartService
}

func NewService(repo *Repository, inv inventoryService, cart cartService) *Service {
    return &Service{repo: repo, invSvc: inv, cartSvc: cart}
}

func (s *Service) CreateFromCart(ctx context.Context, userID, cartID uuid.UUID) (*Order, error) {
	// 1. Load the cart
	c, err := s.cartSvc.Get(ctx, cartID)
	if err != nil {
		return nil, err
	}

	if len(c.Items) == 0 {
		return nil, errors.New("cart is empty")
	}

	// 2. Calculate total + prepare order items
	var total decimal.Decimal
	var orderItems []OrderItem

	for _, item := range c.Items {
		orderItems = append(orderItems, OrderItem{
			VariantID: item.VariantID,
			Quantity:  item.Quantity,
			UnitPrice: item.UnitPrice,
		})
		total = total.Add(item.UnitPrice.Mul(decimal.NewFromInt(int64(item.Quantity))))
	}

	// 3. Create the order
	order := &Order{
		ID:          uuid.New(),
		UserID:      userID,
		Status:      StatusPending,
		TotalAmount: total,
		Currency:    "USD", // or take from cart/config
		Items:       orderItems,
		CreatedAt:   time.Now().UTC(),
	}

	if err := s.repo.Create(ctx, order); err != nil {
		return nil, err
	}

	// 4. Confirm all inventory reservations
	for _, item := range c.Items {
		if item.ReservationID != nil {
			if err := s.invSvc.Confirm(ctx, *item.ReservationID); err != nil {
				// In a real system you might want to compensate / cancel the order here
				return nil, err
			}
		}
	}

	// 5. Clear the cart (reservations are already confirmed, so Clear should not release them)
	if err := s.cartSvc.Clear(ctx, cartID); err != nil {
		// Log the error but don't fail the order
		// log.Printf("failed to clear cart %s: %v", cartID, err)
	}

	return order, nil
}

func (s *Service) PlaceOrder(ctx context.Context, userID, cartID uuid.UUID) (*Order, error) {
    cart, err := s.cartSvc.Get(ctx, cartID)
    if err != nil {
        return nil, err
    }

    // Create order in "pending" state
    order := &Order{ /* ... */ }

    // After successful payment (or inside the same transaction if you want):
    for _, item := range cart.Items {
        if item.ReservationID != nil {
            if err := s.invSvc.Confirm(ctx, *item.ReservationID); err != nil {
                // critical: decide whether to fail the whole order
                return nil, err
            }
        }
    }

    // Clear cart (reservations already confirmed, so Clear should not release)
    _ = s.cartSvc.Clear(ctx, cartID)

    return order, nil
}