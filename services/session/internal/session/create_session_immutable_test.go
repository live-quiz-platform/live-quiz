package session_test

import (
	"context"
	"testing"
	"time"

	"github.com/live-quiz-platform/live-quiz/services/session/internal/session"
	"github.com/live-quiz-platform/live-quiz/services/session/internal/session/postgres"
)

func TestCreateSessionIgnoresLaterQuizBankEdits(t *testing.T) {
	pool := requireCreatePostgres(t)
	repo := postgres.NewRepository(pool)
	quizzes := sampleCreateQuiz()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	saved, err := session.CreateSession(
		ctx,
		activeProfessor(),
		quizzes,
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

	quizzes.quiz.Title = "Edited title"
	quizzes.quiz.TimePerQuestionSeconds = 90
	quizzes.quiz.SpeedBonusEnabled = false
	quizzes.quiz.Questions[0].Text = "Edited question"
	quizzes.quiz.Questions[0].Options[0].IsCorrect = false
	quizzes.quiz.Questions[0].Options[1].IsCorrect = true

	loaded, err := repo.GetByID(ctx, saved.ID)
	if err != nil {
		t.Fatalf("load created session: %v", err)
	}

	if loaded.Title != "Create quiz" {
		t.Errorf("saved title changed after quiz-bank edit: %q", loaded.Title)
	}
	if loaded.TimePerQuestionSeconds != 20 || !loaded.SpeedBonusEnabled {
		t.Errorf("saved settings changed after quiz-bank edit: %+v", loaded)
	}
	if len(loaded.Questions) != 1 || loaded.Questions[0].Text != "What is 2+2?" {
		t.Errorf("saved question changed after quiz-bank edit: %+v", loaded.Questions)
	}
	if !loaded.Questions[0].Options[0].IsCorrect || loaded.Questions[0].Options[1].IsCorrect {
		t.Errorf("saved correctness changed after quiz-bank edit: %+v", loaded.Questions[0].Options)
	}
}
