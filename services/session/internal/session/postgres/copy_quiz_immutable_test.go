package postgres

import (
	"context"
	"testing"
	"time"

	"github.com/live-quiz-platform/live-quiz/services/session/internal/session"
)

func TestSavedQuizCopyIgnoresLaterQuizBankEdits(t *testing.T) {
	pool := requirePostgres(t)
	repo := NewRepository(pool)
	bank := &fakeQuizBank{quiz: sampleQuiz()}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	saved, err := session.SaveQuizCopy(ctx, bank, repo, "prof-1", "quiz-copy-1", "COPY22")
	if err != nil {
		t.Fatalf("save quiz copy: %v", err)
	}
	t.Cleanup(func() {
		cleanupCtx, cleanupCancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cleanupCancel()
		_, _ = pool.Exec(cleanupCtx, `DELETE FROM sessions WHERE id = $1`, saved.ID)
	})

	bank.quiz.Title = "Edited title"
	bank.quiz.TimePerQuestionSeconds = 90
	bank.quiz.SpeedBonusEnabled = false
	bank.quiz.Questions[0].Text = "Edited question"
	bank.quiz.Questions[0].Options[0].IsCorrect = false
	bank.quiz.Questions[0].Options[1].IsCorrect = true
	bank.quiz.Questions = bank.quiz.Questions[:1]

	loaded, err := repo.GetByID(ctx, saved.ID)
	if err != nil {
		t.Fatalf("load saved copy: %v", err)
	}

	if loaded.Title != "Seminar intro" {
		t.Errorf("saved title changed after quiz-bank edit: %q", loaded.Title)
	}
	if loaded.TimePerQuestionSeconds != 25 || !loaded.SpeedBonusEnabled {
		t.Errorf("saved settings changed after quiz-bank edit: %+v", loaded)
	}
	if len(loaded.Questions) != 2 {
		t.Fatalf("saved question count changed after quiz-bank edit: %d", len(loaded.Questions))
	}
	if loaded.Questions[0].Text != "What is 2+2?" {
		t.Errorf("saved question text changed after quiz-bank edit: %q", loaded.Questions[0].Text)
	}
	if !loaded.Questions[0].Options[0].IsCorrect || loaded.Questions[0].Options[1].IsCorrect {
		t.Errorf("saved correctness changed after quiz-bank edit: %+v", loaded.Questions[0].Options)
	}
}
