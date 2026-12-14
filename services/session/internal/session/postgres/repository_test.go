package postgres

import (
	"context"
	"testing"
	"time"

	"github.com/live-quiz-platform/live-quiz/services/session/internal/session"
)

func TestRepositorySavesAndLoadsLobbySession(t *testing.T) {
	pool := requirePostgres(t)
	repo := NewRepository(pool)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	saved, err := repo.Save(ctx, session.Session{
		OwnerID:                "prof-1",
		SourceQuizID:           "quiz-1",
		Title:                  "Saved quiz",
		JoinCode:               "SAVE01",
		TimePerQuestionSeconds: 40,
		SpeedBonusEnabled:      true,
		Questions: []session.Question{
			{
				Position:         1,
				SourceQuestionID: "q1",
				Type:             "TRUE_FALSE",
				Text:             "Sky is blue",
				Options: []session.Option{
					{SourceOptionID: "yes", Position: 1, Text: "True", IsCorrect: true},
					{SourceOptionID: "no", Position: 2, Text: "False", IsCorrect: false},
				},
			},
		},
	})
	if err != nil {
		t.Fatalf("save session: %v", err)
	}

	t.Cleanup(func() {
		cleanupCtx, cleanupCancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cleanupCancel()
		_, _ = pool.Exec(cleanupCtx, `DELETE FROM sessions WHERE id = $1`, saved.ID)
	})

	if saved.ID == "" {
		t.Fatal("expected generated session id")
	}
	if saved.State != session.StateLobby {
		t.Errorf("expected lobby, got %s", saved.State)
	}
	if saved.CurrentQuestionPosition != nil {
		t.Errorf("expected no current question, got %v", *saved.CurrentQuestionPosition)
	}
	if saved.DeadlineAt != nil {
		t.Errorf("expected no deadline, got %v", *saved.DeadlineAt)
	}

	loaded, err := repo.GetByID(ctx, saved.ID)
	if err != nil {
		t.Fatalf("load session: %v", err)
	}

	if loaded.Title != "Saved quiz" || loaded.JoinCode != "SAVE01" {
		t.Errorf("unexpected loaded session: %+v", loaded)
	}
	if loaded.OwnerID != "prof-1" || loaded.SourceQuizID != "quiz-1" {
		t.Errorf("unexpected owner or quiz: %+v", loaded)
	}
	if loaded.TimePerQuestionSeconds != 40 || !loaded.SpeedBonusEnabled {
		t.Errorf("unexpected settings: %+v", loaded)
	}
	if len(loaded.Questions) != 1 {
		t.Fatalf("expected 1 question, got %d", len(loaded.Questions))
	}
	question := loaded.Questions[0]
	if question.Position != 1 || question.Text != "Sky is blue" {
		t.Errorf("unexpected question: %+v", question)
	}
	if len(question.Options) != 2 {
		t.Fatalf("expected 2 options, got %d", len(question.Options))
	}
	if !question.Options[0].IsCorrect || question.Options[1].IsCorrect {
		t.Errorf("is_correct was not stored: %+v", question.Options)
	}
}
