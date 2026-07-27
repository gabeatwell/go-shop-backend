# Go Shop Backend

A clean, modular, production-ready e-commerce backend written in Go.
Designed as a **reusable template** you can clone and extend for real shops.

It follows a modular monolith architecture with clear domain boundaries so you can later extract services if needed.

---

## Features

- **Catalog** – Products & variants
- **Inventory** – Stock tracking + reservation system (prevents overselling)
- **Cart** – Guest & authenticated carts with stock reservations
- **Orders** – Full order lifecycle
- **Background Worker** – Expired reservation cleanup (easily extensible)
- **PostgreSQL** + migrations
- **Redis** ready (for carts, sessions, rate limiting, queues)
- **OpenAPI 3** specification
- **Makefile** with common development tasks
- Clean architecture (Domain → Repository → Service → Handler)

---

## Tech Stack

| Layer                  | Choice                                           |
| ---------------------- | ------------------------------------------------ |
| Language               | Go 1.22+                                         |
| HTTP Router            | Chi                                              |
| Database               | PostgreSQL + pgx                                 |
| Migrations             | golang-migrate                                   |
| Config                 | envconfig                                        |
| Money                  | shopspring/decimal                               |
| Auth (to be added)     | JWT                                              |
| Payments (to be added) | Stripe                                           |
| Background jobs        | Simple ticker (easy to replace with Asynq/River) |

---

## Project Structure

```text
.
├── cmd/
│   ├── api/                  # HTTP server
│   └── worker/               # Background jobs
├── internal/
│   ├── platform/             # Shared infrastructure
│   │   ├── config/
│   │   ├── database/
│   │   ├── auth/             # (you will add this)
│   │   └── middleware/
│   ├── catalog/
│   ├── inventory/
│   ├── cart/
│   ├── order/
│   ├── user/                 # (you will add this)
│   └── payment/              # (you will add this)
├── migrations/
├── api/
│   └── openapi.yaml
├── Makefile
├── docker-compose.yml
└── README.md
```

## Getting Started

### Prerequisites

- Go 1.22+
- Docker & Docker Compose
- [golang-migrate](https://github.com/golang-migrate/migrate) CLI

```bash
go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest
```

1. Clone and setup

```text
git clone your-repo-url> my-shop
cd my-shop

cp .env.example .env
# Edit .env with your values
```

- Start infrastructure

```bash
make docker-up
```

- Run migrations

```bash
make migrate-up
```

- Run application

```bash
# Run both API + Worker
make run

# Or separately
make api
make worker
```

API will be available at `http://localhost:8080`

---

### Configuration

All configuration is done via environment variables (see .env.example):

```text
HTTP_PORT=:8080
DATABASE_URL=postgres://ecommerce:ecommerce@localhost:5432/ecommerce?sslmode=disable
REDIS_URL=redis://localhost:6379
JWT_SECRET=change-me-to-a-long-random-string
STRIPE_SECRET_KEY=sk_test_...
STRIPE_WEBHOOK_SECRET=whsec_...
```

---

### Adding authentication

- Create the user domain

```bash
mkdir -p internal/user
```

Create the usual files: `domain.go`, `repository.go`, `service.go`, `handler.go`.

Minimum user model:

```go
type User struct {
    ID           uuid.UUID
    Email        string
    PasswordHash string
    Role         string    // "customer" | "admin"
    CreatedAt    time.Time
}
```

- JWT Helpers

Put JWT generation/validation in `auth`.

- Auth middleware

Create `internal/platform/middleware/auth.go`:

```go
func Auth(jwtSecret string) func(http.Handler) http.Handler {
    return func(next http.Handler) http.Handler {
        return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
            // Extract Bearer token
            // Parse & validate JWT
            // Put userID + role into context
            next.ServeHTTP(w, r)
        })
    }
}
```

- Protect routes

in `main.go`:

```go
r.Route("/v1", func(r chi.Router) {
    // Public
    r.Mount("/products", catalogHandler.Routes())

    // Protected
    r.Group(func(r chi.Router) {
        r.Use(middleware.Auth(cfg.JWTSecret))
        r.Mount("/cart", cartHandler.Routes())
        r.Mount("/orders", orderHandler.Routes())
    })
})
```

- Recommended endpoints:

```bash
POST /v1/auth/register
POST /v1/auth/login
POST /v1/auth/refresh
GET /v1/users/me
```

---

### Adding Stripe Payments

- Create payment domain:

```bash
mkdir -p internal/payment
```

- Install stripe sdk

```go
go get github.com/stripe/stripe-go/v81
```

- Core flow

Recommended pattern:

**Client calls POST /v1/checkout with cart_id**
**Backend creates an Order in pending status**
**Backend creates a Stripe PaymentIntent**
**Backend returns client_secret to the frontend**
**Frontend confirms payment with Stripe.js**
**Stripe sends webhook → POST /v1/webhooks/stripe**
**Webhook handler:**
**Verifies signature**
**Marks order as paid**
**Calls inventory.Confirm() on all reservations**
**Clears cart**
**Enqueues confirmation email**

-- Important implementation notes --
**Always use Idempotency-Key when creating PaymentIntents**
**Store stripe_payment_intent_id on the Order**
**Make the webhook handler fully idempotent**
**Never trust the frontend for payment success — only trust the webhook**

example webhook route:

```go
r.Post("/webhooks/stripe", paymentHandler.HandleStripeWebhook)
```

---

### Inventory Reservation System,

This template already includes a robust reservation system:

| Action                | Effect on stock                       |
| --------------------- | ------------------------------------- |
| Add to cart           | `available -= qty`, `reserved += qty` |
| Cart timeout / remove | Stock returned                        |
| Successful payment    | Reservation confirmed (stock sold)    |
| Failed payment        | Reservation released                  |

A background job in the worker releases expired reservations every 2 minutes.

---

## How to Add a New Domain

1. Create folder under `internal/`
2. Follow the existing pattern (`domain.go` → `repository.go` → `service.go` → `handler.go`)
3. Add routes in `cmd/api/main.go`
4. Add any new tables via a migration:

```bash
make migrate-create name=create_reviews
```

---

## Background Jobs

Current jobs live in `cmd/worker/main.go`.

To add a new periodic job:

```go
go runPeriodic(ctx, 5*time.Minute, func(ctx context.Context) {
    // your job
})
```

---

## API Documentation

The OpenAPI specification lives in:

`api/openapi.yaml`

(You can view it with Swagger UI, Redoc, or generate a Go server/client later with oapi-codegen.)

---

## Common Make commands

```bash
make run              # API + Worker
make api              # Only API
make worker           # Only Worker
make build            # Build binaries
make test             # Run tests
make migrate-up       # Apply migrations
make migrate-down     # Rollback last migration
make migrate-create name=xxx
make docker-up        # Start Postgres + Redis
make docker-down
make tidy
```

---

## Production Checklist

- [ ] Change `JWT_SECRET` to a long random value
- [ ] Use strong database credentials
- [ ] Enable SSL for PostgreSQL
- [ ] Set up proper Stripe webhook endpoint (with signature verification)
- [ ] Add rate limiting middleware
- [ ] Add structured logging (slog / zerolog)
- [ ] Add OpenTelemetry tracing
- [ ] Add health & readiness endpoints
- [ ] Run the worker as a separate deployment
- [ ] Use a real job queue (Asynq/River) instead of tickers

---

## Roadmap / What You May Want to Add Next

- User accounts + addresses
- Product images (S3 / Cloudflare R2)
- Categories & collections
- Discount codes / promotions
- Tax calculation
- Shipping rate calculation
- Admin panel endpoints
- Search (Meilisearch or Postgres full-text)
- Email notifications
- Multi-currency
- Multi-warehouse inventory
