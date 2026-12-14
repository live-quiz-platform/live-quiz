package session_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/live-quiz-platform/live-quiz/services/session/internal/session"
	"github.com/live-quiz-platform/live-quiz/services/session/internal/session/postgres"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestCreateSessionStoresLobbyAndSixCharacterCode(t *testing.T) {
	pool := requireCreatePostgres(t)
	repo := postgres.NewRepository(pool)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	saved, err := session.CreateSession(
		ctx,
		activeProfessor(),
		sampleCreateQuiz(),
		repo,
		"prof-1",
		session.RoleProfessor,
		"quiz-create-1",
	)
	if err != nil {
		t.Fatalf("CreateSession: %v", err)
	}
	t.Cleanup(func() {
		cleanupCtx, cleanupCancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cleanupCancel()
		_, _ = pool.Exec(cleanupCtx, `DELETE FROM sessions WHERE id = $1`, saved.ID)
	})

	loaded, err := repo.GetByID(ctx, saved.ID)
	if err != nil {
		t.Fatalf("load created session: %v", err)
	}
	if loaded.State != session.StateLobby {
		t.Fatalf("stored state %q, want lobby", loaded.State)
	}
	if len(loaded.JoinCode) != session.JoinCodeLength {
		t.Fatalf("stored join code %q is not 6 characters", loaded.JoinCode)
	}
	for _, char := range loaded.JoinCode {
		if !strings.ContainsRune(session.JoinCodeAlphabet, char) {
			t.Fatalf("stored join code %q uses character %q outside the alphabet", loaded.JoinCode, string(char))
		}
	}
	if len(loaded.Questions) != 1 || !loaded.Questions[0].Options[0].IsCorrect {
		t.Fatalf("stored copy lost is_correct: %+v", loaded.Questions)
	}
}

func TestCreateSessionRejectsStudentInactiveMissingAndEmptyQuiz(t *testing.T) {
	pool := requireCreatePostgres(t)
	repo := postgres.NewRepository(pool)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	_, err := session.CreateSession(
		ctx,
		activeProfessor(),
		sampleCreateQuiz(),
		repo,
		"student-1",
		session.RoleStudent,
		"quiz-create-1",
	)
	if status.Code(err) != codes.PermissionDenied {
		t.Fatalf("student CreateSession code = %v, want PermissionDenied", status.Code(err))
	}

	inactive := activeProfessor()
	inactive.user.IsActive = false
	_, err = session.CreateSession(
		ctx,
		inactive,
		sampleCreateQuiz(),
		repo,
		"prof-1",
		session.RoleProfessor,
		"quiz-create-1",
	)
	if status.Code(err) != codes.FailedPrecondition {
		t.Fatalf("inactive professor CreateSession code = %v, want FailedPrecondition", status.Code(err))
	}

	_, err = session.CreateSession(
		ctx,
		activeProfessor(),
		missingQuiz{},
		repo,
		"prof-1",
		session.RoleProfessor,
		"missing-quiz",
	)
	if status.Code(err) != codes.NotFound {
		t.Fatalf("missing quiz CreateSession code = %v, want NotFound", status.Code(err))
	}

	empty := sampleCreateQuiz()
	empty.quiz.Questions = nil
	_, err = session.CreateSession(
		ctx,
		activeProfessor(),
		empty,
		repo,
		"prof-1",
		session.RoleProfessor,
		"quiz-create-1",
	)
	if status.Code(err) != codes.FailedPrecondition {
		t.Fatalf("empty quiz CreateSession code = %v, want FailedPrecondition", status.Code(err))
	}
}

type missingQuiz struct{}

func (missingQuiz) GetQuiz(context.Context, string, string) (session.QuizSnapshot, error) {
	return session.QuizSnapshot{}, status.Error(codes.NotFound, "quiz not found")
}
