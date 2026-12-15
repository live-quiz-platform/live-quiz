package postgres

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/live-quiz-platform/live-quiz/services/session/internal/session"
)

var errNoMoreJoinCodes = errors.New("no more join codes")

type scriptedJoinCodeSource struct {
	codes []string
	next  int
}

func (s *scriptedJoinCodeSource) Next() (string, error) {
	if s.next >= len(s.codes) {
		return "", errNoMoreJoinCodes
	}
	code := s.codes[s.next]
	s.next++
	return code, nil
}

func TestAllocateJoinCodeSkipsCodeHeldByOpenSession(t *testing.T) {
	pool := requirePostgres(t)
	repo := NewRepository(pool)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	saved, err := repo.Save(ctx, session.Session{
		OwnerID:                "prof-1",
		SourceQuizID:           "quiz-1",
		Title:                  "Open lobby",
		JoinCode:               "HOLD55",
		TimePerQuestionSeconds: 20,
	})
	if err != nil {
		t.Fatalf("save open session: %v", err)
	}
	t.Cleanup(func() {
		cleanupCtx, cleanupCancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cleanupCancel()
		_, _ = pool.Exec(cleanupCtx, `DELETE FROM sessions WHERE id = $1`, saved.ID)
	})

	code, err := session.AllocateJoinCode(
		ctx,
		&scriptedJoinCodeSource{codes: []string{"HOLD55", "NEXT66"}},
		repo,
	)
	if err != nil {
		t.Fatalf("allocate join code: %v", err)
	}
	if code == "HOLD55" {
		t.Fatal("returned a code still held by an open session")
	}
	if code != "NEXT66" {
		t.Fatalf("expected NEXT66 after collision, got %s", code)
	}

	var openCount int
	if err := pool.QueryRow(
		ctx,
		`SELECT COUNT(*) FROM sessions WHERE join_code = $1 AND state <> 'finished'`,
		code,
	).Scan(&openCount); err != nil {
		t.Fatalf("check allocated code: %v", err)
	}
	if openCount != 0 {
		t.Fatalf("allocated code %s is already held by an open session", code)
	}
}

func TestAllocateJoinCodeReusesCodeAfterSessionFinishes(t *testing.T) {
	pool := requirePostgres(t)
	repo := NewRepository(pool)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	saved, err := repo.Save(ctx, session.Session{
		OwnerID:                "prof-1",
		SourceQuizID:           "quiz-1",
		Title:                  "Soon finished",
		JoinCode:               "FREE77",
		TimePerQuestionSeconds: 20,
	})
	if err != nil {
		t.Fatalf("save session: %v", err)
	}
	t.Cleanup(func() {
		cleanupCtx, cleanupCancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cleanupCancel()
		_, _ = pool.Exec(cleanupCtx, `DELETE FROM sessions WHERE join_code = $1`, "FREE77")
	})

	if _, err := pool.Exec(
		ctx,
		`UPDATE sessions SET state = 'finished' WHERE id = $1`,
		saved.ID,
	); err != nil {
		t.Fatalf("finish session: %v", err)
	}

	code, err := session.AllocateJoinCode(
		ctx,
		&scriptedJoinCodeSource{codes: []string{"FREE77"}},
		repo,
	)
	if err != nil {
		t.Fatalf("allocate join code after finish: %v", err)
	}
	if code != "FREE77" {
		t.Fatalf("expected FREE77 to be reusable after finish, got %s", code)
	}

	reused, err := repo.Save(ctx, session.Session{
		OwnerID:                "prof-2",
		SourceQuizID:           "quiz-2",
		Title:                  "Reuse code",
		JoinCode:               code,
		TimePerQuestionSeconds: 20,
	})
	if err != nil {
		t.Fatalf("partial unique index blocked a code freed by finish: %v", err)
	}
	t.Cleanup(func() {
		cleanupCtx, cleanupCancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cleanupCancel()
		_, _ = pool.Exec(cleanupCtx, `DELETE FROM sessions WHERE id = $1`, reused.ID)
	})
}
