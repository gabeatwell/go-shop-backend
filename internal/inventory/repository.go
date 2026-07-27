package inventory

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
    ErrInsufficientStock = errors.New("insufficient stock")
    ErrReservationNotFound = errors.New("reservation not found")
)

type Repository struct {
    db *pgxpool.Pool
}

func NewRepository(db *pgxpool.Pool) *Repository {
    return &Repository{db: db}
}

// GetStock returns current available + reserved for a variant
func (r *Repository) GetStock(ctx context.Context, variantID uuid.UUID) (*Stock, error) {
    var s Stock
    err := r.db.QueryRow(ctx, `
        SELECT variant_id, available, reserved
        FROM inventory WHERE variant_id = $1`, variantID).
        Scan(&s.VariantID, &s.Available, &s.Reserved)
    if err != nil {
        return nil, err
    }
    return &s, nil
}

// Reserve atomically reduces available and increases reserved.
// It also creates a reservation record with TTL.
func (r *Repository) Reserve(ctx context.Context, variantID uuid.UUID, qty int, cartID, userID *uuid.UUID, ttl time.Duration) (*Reservation, error) {
    tx, err := r.db.Begin(ctx)
    if err != nil {
        return nil, err
    }
    defer tx.Rollback(ctx)

    // Lock the row
    var available, reserved int
    err = tx.QueryRow(ctx, `
        SELECT available, reserved FROM inventory
        WHERE variant_id = $1 FOR UPDATE`, variantID).
        Scan(&available, &reserved)
    if err != nil {
        return nil, err
    }

    if available < qty {
        return nil, ErrInsufficientStock
    }

    // Update stock
    _, err = tx.Exec(ctx, `
        UPDATE inventory
        SET available = available - $1,
            reserved  = reserved + $1,
            updated_at = now()
        WHERE variant_id = $2`, qty, variantID)
    if err != nil {
        return nil, err
    }

    // Create reservation record
    res := &Reservation{
        ID:        uuid.New(),
        VariantID: variantID,
        Quantity:  qty,
        CartID:    cartID,
        UserID:    userID,
        Status:    "active",
        ExpiresAt: time.Now().UTC().Add(ttl),
        CreatedAt: time.Now().UTC(),
    }

    _, err = tx.Exec(ctx, `
        INSERT INTO inventory_reservations
            (id, variant_id, quantity, cart_id, user_id, status, expires_at, created_at)
        VALUES ($1,$2,$3,$4,$5,$6,$7,$8)`,
        res.ID, res.VariantID, res.Quantity, res.CartID, res.UserID,
        res.Status, res.ExpiresAt, res.CreatedAt)
    if err != nil {
        return nil, err
    }

    if err := tx.Commit(ctx); err != nil {
        return nil, err
    }
    return res, nil
}

// Release returns stock from a reservation (cart abandoned, timeout, etc.)
func (r *Repository) Release(ctx context.Context, reservationID uuid.UUID) error {
    tx, err := r.db.Begin(ctx)
    if err != nil {
        return err
    }
    defer tx.Rollback(ctx)

    var variantID uuid.UUID
    var qty int
    var status string

    err = tx.QueryRow(ctx, `
        SELECT variant_id, quantity, status
        FROM inventory_reservations
        WHERE id = $1 FOR UPDATE`, reservationID).
        Scan(&variantID, &qty, &status)
    if err != nil {
        if errors.Is(err, pgx.ErrNoRows) {
            return ErrReservationNotFound
        }
        return err
    }

    if status != "active" {
        return nil // already handled
    }

    // Return stock
    _, err = tx.Exec(ctx, `
        UPDATE inventory
        SET available = available + $1,
            reserved  = reserved - $1,
            updated_at = now()
        WHERE variant_id = $2`, qty, variantID)
    if err != nil {
        return err
    }

    _, err = tx.Exec(ctx, `
        UPDATE inventory_reservations
        SET status = 'released'
        WHERE id = $1`, reservationID)
    if err != nil {
        return err
    }

    return tx.Commit(ctx)
}

// Confirm moves reservation → sold (called after successful payment)
func (r *Repository) Confirm(ctx context.Context, reservationID uuid.UUID) error {
    tx, err := r.db.Begin(ctx)
    if err != nil {
        return err
    }
    defer tx.Rollback(ctx)

    var variantID uuid.UUID
    var qty int
    var status string

    err = tx.QueryRow(ctx, `
        SELECT variant_id, quantity, status
        FROM inventory_reservations
        WHERE id = $1 FOR UPDATE`, reservationID).
        Scan(&variantID, &qty, &status)
    if err != nil {
        return err
    }
    if status != "active" {
        return nil
    }

    // Only reduce reserved (available was already reduced at reserve time)
    _, err = tx.Exec(ctx, `
        UPDATE inventory
        SET reserved = reserved - $1,
            updated_at = now()
        WHERE variant_id = $2`, qty, variantID)
    if err != nil {
        return err
    }

    _, err = tx.Exec(ctx, `
        UPDATE inventory_reservations
        SET status = 'confirmed'
        WHERE id = $1`, reservationID)
    if err != nil {
        return err
    }

    return tx.Commit(ctx)
}

// ReleaseExpired is called by a background job
func (r *Repository) ReleaseExpired(ctx context.Context) (int, error) {
    // Find expired active reservations and release them one by one
    // (or in a smarter batch if volume is high)
    rows, err := r.db.Query(ctx, `
        SELECT id FROM inventory_reservations
        WHERE status = 'active' AND expires_at < now()`)
    if err != nil {
        return 0, err
    }
    defer rows.Close()

    count := 0
    for rows.Next() {
        var id uuid.UUID
        if err := rows.Scan(&id); err != nil {
            return count, err
        }
        if err := r.Release(ctx, id); err != nil {
            // log and continue
            continue
        }
        count++
    }
    return count, nil
}