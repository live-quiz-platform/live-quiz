package postgres

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/live-quiz-platform/live-quiz/services/session/internal/config"
	"github.com/live-quiz-platform/live-quiz/services/session/internal/database"
)

func requirePostgres(t *testing.T) *pgxpool.Pool {
	t.Helper()

	if os.Getenv("POSTGRES_HOST") == "" {
		t.Skip("PostgreSQL environment variables are not configured")
	}

	cfg, err := config.Load()
	if err != nil {
		t.Fatalf("load configuration: %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	pool, err := database.NewPostgresPool(ctx, cfg.Postgres)
	if err != nil {
		t.Fatalf("connect to PostgreSQL: %v", err)
	}
	t.Cleanup(pool.Close)

	return pool
}

func TestMigrateCreatesSessionTables(t *testing.T) {
	pool := requirePostgres(t)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	for _, table := range []string{"sessions", "session_questions", "session_options"} {
		var exists bool
		err := pool.QueryRow(
			ctx,
			`SELECT EXISTS (
				SELECT 1
				FROM information_schema.tables
				WHERE table_schema = 'public' AND table_name = $1
			)`,
			table,
		).Scan(&exists)
		if err != nil {
			t.Fatalf("check table %s: %v", table, err)
		}
		if !exists {
			t.Fatalf("expected table %s after migrate", table)
		}
	}
}

func TestSessionsTableColumns(t *testing.T) {
	pool := requirePostgres(t)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	required := []string{
		"id",
		"owner_id",
		"source_quiz_id",
		"title",
		"join_code",
		"state",
		"time_per_question_seconds",
		"speed_bonus_enabled",
		"created_at",
		"current_question_position",
		"deadline_at",
		"scheduled_at",
		"course_id",
	}

	for _, column := range required {
		var exists bool
		err := pool.QueryRow(
			ctx,
			`SELECT EXISTS (
				SELECT 1
				FROM information_schema.columns
				WHERE table_schema = 'public'
					AND table_name = 'sessions'
					AND column_name = $1
			)`,
			column,
		).Scan(&exists)
		if err != nil {
			t.Fatalf("check sessions.%s: %v", column, err)
		}
		if !exists {
			t.Fatalf("expected sessions.%s", column)
		}
	}
}

func TestNewSessionDefaultsToLobbyWithoutQuestion(t *testing.T) {
	pool := requirePostgres(t)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var (
		id              string
		state           string
		current         *int
		deadline        *time.Time
		joinCode        string
		timePerQuestion int
		speedBonus      bool
	)

	err := pool.QueryRow(
		ctx,
		`INSERT INTO sessions (
			owner_id,
			source_quiz_id,
			title,
			join_code,
			time_per_question_seconds,
			speed_bonus_enabled
		) VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id::text, state, current_question_position, deadline_at,
			join_code, time_per_question_seconds, speed_bonus_enabled`,
		"prof-1",
		"quiz-1",
		"Seminar quiz",
		"ABC234",
		30,
		false,
	).Scan(
		&id,
		&state,
		&current,
		&deadline,
		&joinCode,
		&timePerQuestion,
		&speedBonus,
	)
	if err != nil {
		t.Fatalf("insert lobby session: %v", err)
	}

	t.Cleanup(func() {
		cleanupCtx, cleanupCancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cleanupCancel()
		_, _ = pool.Exec(cleanupCtx, `DELETE FROM sessions WHERE id = $1`, id)
	})

	if id == "" {
		t.Fatal("expected generated session id")
	}
	if state != "lobby" {
		t.Errorf("expected state lobby, got %s", state)
	}
	if current != nil {
		t.Errorf("expected no current question, got %v", *current)
	}
	if deadline != nil {
		t.Errorf("expected no deadline, got %v", *deadline)
	}
	if joinCode != "ABC234" {
		t.Errorf("unexpected join code: %s", joinCode)
	}
	if timePerQuestion != 30 {
		t.Errorf("expected time_per_question_seconds 30, got %d", timePerQuestion)
	}
	if speedBonus {
		t.Error("expected speed_bonus_enabled false")
	}
}
