// cmd/worker/main.go
package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/joho/godotenv"

	"github.com/gabeatwell/shop-backend/internal/inventory"
	"github.com/gabeatwell/shop-backend/internal/platform/config"
	"github.com/gabeatwell/shop-backend/internal/platform/database"
	// "github.com/gabeatwell/shop-backend/internal/platform/logger" // optional structured logger
)

func main() {
	// Load .env in development
	_ = godotenv.Load()

	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("failed to load config: %v", err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Database
	db, err := database.NewPool(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("failed to connect to database: %v", err)
	}
	defer db.Close()

	// Services
	invRepo := inventory.NewRepository(db)
	invSvc := inventory.NewService(invRepo)

	// -------------------------------------------------------
	// Background jobs
	// -------------------------------------------------------

	// 1. Release expired inventory reservations (every 2 minutes)
	go runPeriodic(ctx, 2*time.Minute, func(ctx context.Context) {
		count, err := invSvc.ReleaseExpired(ctx)
		if err != nil {
			log.Printf("[worker] failed to release expired reservations: %v", err)
			return
		}
		if count > 0 {
			log.Printf("[worker] released %d expired reservations", count)
		}
	})

	// 2. Example of another job you might add later
	// go runPeriodic(ctx, 5*time.Minute, func(ctx context.Context) {
	//     // e.g. clean old carts, send abandoned-cart emails, etc.
	// })

	// 3. If you later introduce Asynq / River / NATS, start the consumer here
	// go startAsynqWorker(ctx, cfg, invSvc, ...)

	log.Println("[worker] started")

	// Graceful shutdown
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop

	log.Println("[worker] shutting down...")
	cancel()                       // stop all periodic jobs
	time.Sleep(2 * time.Second)    // give in-flight work a moment to finish
	log.Println("[worker] stopped")
}

// runPeriodic runs fn immediately and then every interval until ctx is cancelled.
func runPeriodic(ctx context.Context, interval time.Duration, fn func(context.Context)) {
	// Run once at startup
	fn(ctx)

	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			fn(ctx)
		}
	}
}