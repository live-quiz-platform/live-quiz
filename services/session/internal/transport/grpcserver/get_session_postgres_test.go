package grpcserver

import (
	"context"
	"strings"
	"testing"
	"time"

	sessionv1 "github.com/live-quiz-platform/live-quiz/services/session/api/session/v1"
	"github.com/live-quiz-platform/live-quiz/services/session/internal/config"
	"github.com/live-quiz-platform/live-quiz/services/session/internal/database"
	"github.com/live-quiz-platform/live-quiz/services/session/internal/session/postgres"
	"google.golang.org/protobuf/encoding/protojson"
)

func TestProfessorGetSessionOmitsStoredIsCorrect(t *testing.T) {
	client := startSessionClient(t, professorUser(), sampleQuiz())

	cfg, err := config.Load()
	if err != nil {
		t.Skip("PostgreSQL environment variables are not configured")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	pool, err := database.NewPostgresPool(ctx, cfg.Postgres)
	if err != nil {
		t.Fatalf("connect to PostgreSQL: %v", err)
	}
	t.Cleanup(pool.Close)

	callCtx, callCancel := context.WithTimeout(callerContext("prof-1", "professor"), 5*time.Second)
	defer callCancel()

	created, err := client.CreateSession(callCtx, &sessionv1.CreateSessionRequest{QuizId: "quiz-1"})
	if err != nil {
		t.Fatalf("CreateSession: %v", err)
	}
	t.Cleanup(func() {
		cleanupCtx, cleanupCancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cleanupCancel()
		_, _ = pool.Exec(cleanupCtx, `DELETE FROM sessions WHERE id = $1`, created.GetSessionId())
	})

	stored, err := postgres.NewRepository(pool).GetByID(callCtx, created.GetSessionId())
	if err != nil {
		t.Fatalf("load stored session: %v", err)
	}
	if len(stored.Questions) == 0 || !stored.Questions[0].Options[0].IsCorrect {
		t.Fatalf("stored session lost is_correct: %+v", stored.Questions)
	}

	got, err := client.GetSession(callCtx, &sessionv1.GetSessionRequest{SessionId: created.GetSessionId()})
	if err != nil {
		t.Fatalf("GetSession: %v", err)
	}
	if got.GetState() != sessionv1.SessionState_SESSION_STATE_LOBBY {
		t.Fatalf("expected lobby, got %s", got.GetState())
	}

	payload, err := protojson.Marshal(got)
	if err != nil {
		t.Fatalf("marshal GetSession response: %v", err)
	}
	if strings.Contains(string(payload), "isCorrect") || strings.Contains(string(payload), "is_correct") {
		t.Fatalf("GetSession exposed is_correct: %s", payload)
	}
}
