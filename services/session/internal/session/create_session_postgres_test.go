package session_test

import (
	"context"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/live-quiz-platform/live-quiz/services/session/internal/config"
	"github.com/live-quiz-platform/live-quiz/services/session/internal/database"
	"github.com/live-quiz-platform/live-quiz/services/session/internal/identity"
	"github.com/live-quiz-platform/live-quiz/services/session/internal/session"
	"github.com/live-quiz-platform/live-quiz/services/session/internal/session/postgres"
)

type stubUsers struct {
	user identity.User
}

func (s stubUsers) GetUser(context.Context, string) (identity.User, error) {
	return s.user, nil
}

type stubQuizzes struct {
	quiz session.QuizSnapshot
}

func (s *stubQuizzes) GetQuiz(context.Context, string, string) (session.QuizSnapshot, error) {
	return s.quiz, nil
}

type sequenceCodes struct {
	codes []string
	index int
}

func (s *sequenceCodes) Next() (string, error) {
	if s.index >= len(s.codes) {
		return "", errNoJoinCodes()
	}
	code := s.codes[s.index]
	s.index++
	return code, nil
}

func errNoJoinCodes() error {
	return errTest("no join codes left")
}

type errTest string

func (e errTest) Error() string { return string(e) }

func requireCreatePostgres(t *testing.T) *pgxpool.Pool {
	t.Helper()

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
	return pool
}

func activeProfessor() stubUsers {
	return stubUsers{user: identity.User{
		UserID:      "prof-1",
		DisplayName: "Prof Test",
		Role:        "professor",
		IsActive:    true,
	}}
}

func sampleCreateQuiz() *stubQuizzes {
	return &stubQuizzes{quiz: session.QuizSnapshot{
		ID:                     "quiz-create-1",
		Title:                  "Create quiz",
		TimePerQuestionSeconds: 20,
		SpeedBonusEnabled:      true,
		Questions: []session.QuizQuestionSnapshot{
			{
				Position:         1,
				SourceQuestionID: "q-1",
				Type:             "SINGLE_CHOICE",
				Text:             "What is 2+2?",
				Options: []session.QuizOptionSnapshot{
					{ID: "opt-a", Text: "4", IsCorrect: true},
					{ID: "opt-b", Text: "5", IsCorrect: false},
				},
			},
		},
	}}
}

func TestCreateSessionRegeneratesCollidingJoinCode(t *testing.T) {
	pool := requireCreatePostgres(t)
	repo := postgres.NewRepository(pool)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	held, err := repo.Save(ctx, session.Session{
		OwnerID:                "prof-held",
		SourceQuizID:           "quiz-held",
		Title:                  "Held session",
		JoinCode:               "ABCDEF",
		TimePerQuestionSeconds: 15,
	})
	if err != nil {
		t.Fatalf("save held session: %v", err)
	}
	t.Cleanup(func() {
		cleanupCtx, cleanupCancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cleanupCancel()
		_, _ = pool.Exec(cleanupCtx, `DELETE FROM sessions WHERE id = $1`, held.ID)
	})

	codes := &sequenceCodes{codes: []string{"ABCDEF", "KLMNPQ"}}
	saved, err := session.CreateSessionWithCodes(
		ctx,
		activeProfessor(),
		sampleCreateQuiz(),
		repo,
		codes,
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

	if saved.JoinCode == "ABCDEF" {
		t.Fatal("CreateSession returned a join code held by an open session")
	}
	if saved.JoinCode != "KLMNPQ" {
		t.Fatalf("expected regenerated join code KLMNPQ, got %q", saved.JoinCode)
	}

	loaded, err := repo.GetByID(ctx, saved.ID)
	if err != nil {
		t.Fatalf("load created session: %v", err)
	}
	if loaded.JoinCode != "KLMNPQ" {
		t.Fatalf("stored join code %q, want regenerated KLMNPQ", loaded.JoinCode)
	}
}
