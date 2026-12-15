package database

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/live-quiz-platform/live-quiz/services/session/internal/config"
)

func TestNewPostgresPool_Connects(t *testing.T) {
	if os.Getenv("POSTGRES_HOST") == "" {
		t.Skip("PostgreSQL environment variables are not configured")
	}

	cfg, err := config.Load()
	if err != nil {
		t.Fatalf("load configuration: %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	pool, err := NewPostgresPool(ctx, cfg.Postgres)
	if err != nil {
		t.Fatalf("connect to PostgreSQL: %v", err)
	}
	t.Cleanup(pool.Close)

	if err := pool.Ping(ctx); err != nil {
		t.Fatalf("ping PostgreSQL: %v", err)
	}
}
