package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/joho/godotenv"

	"github.com/gabeatwell/shop-backend/internal/catalog"
	"github.com/gabeatwell/shop-backend/internal/platform/config"
	"github.com/gabeatwell/shop-backend/internal/platform/database"
	// ... other domains
)

func main() {
    _ = godotenv.Load()
    cfg, err := config.Load() // implement Load with envconfig
    if err != nil {
        log.Fatal(err)
    }

    ctx := context.Background()
    db, err := database.NewPool(ctx, cfg.DatabaseURL)
    if err != nil {
        log.Fatal(err)
    }
    defer db.Close()

    // Repositories
    catalogRepo := catalog.NewRepository(db)
    // inventoryRepo := ...
    // orderRepo := ...

    // Services
    catalogSvc := catalog.NewService(catalogRepo)
    // invSvc := inventory.NewService(...)
    // orderSvc := order.NewService(orderRepo, invSvc, cartSvc)

    // Handlers
    catalogHandler := catalog.NewHandler(catalogSvc)
    // orderHandler := order.NewHandler(orderSvc)

    r := chi.NewRouter()
    r.Use(middleware.RequestID)
    r.Use(middleware.RealIP)
    r.Use(middleware.Logger)
    r.Use(middleware.Recoverer)
    r.Use(middleware.Timeout(60 * time.Second))

    // Public routes
    r.Route("/v1", func(r chi.Router) {
        r.Mount("/products", catalogHandler.Routes())
        // r.Mount("/orders", orderHandler.Routes())
        // r.Mount("/cart", ...)
    })

    // Admin routes (protected)
    // r.Group(func(r chi.Router) {
    //     r.Use(authMiddleware)
    //     ...
    // })

    srv := &http.Server{Addr: cfg.HTTPPort, Handler: r}

    go func() {
        log.Printf("listening on %s", cfg.HTTPPort)
        if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
            log.Fatal(err)
        }
    }()

    // Graceful shutdown
    stop := make(chan os.Signal, 1)
    signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
    <-stop

    ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
    defer cancel()
    srv.Shutdown(ctx)
}