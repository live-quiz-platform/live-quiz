package postgres

import (
	"context"
	"testing"
	"time"

	"github.com/live-quiz-platform/live-quiz/services/session/internal/session"
)

type fakeQuizBank struct {
	quiz session.QuizSnapshot
}

func (f *fakeQuizBank) GetQuiz(_ context.Context, _, quizID string) (session.QuizSnapshot, error) {
	if f.quiz.ID != quizID {
		return session.QuizSnapshot{}, errQuizMissing
	}
	return cloneQuiz(f.quiz), nil
}

var errQuizMissing = errString("quiz not found")

type errString string

func (e errString) Error() string { return string(e) }

func cloneQuiz(quiz session.QuizSnapshot) session.QuizSnapshot {
	copied := quiz
	copied.Questions = make([]session.QuizQuestionSnapshot, len(quiz.Questions))
	for i, question := range quiz.Questions {
		copied.Questions[i] = question
		copied.Questions[i].Options = append([]session.QuizOptionSnapshot(nil), question.Options...)
	}
	return copied
}

func sampleQuiz() session.QuizSnapshot {
	return session.QuizSnapshot{
		ID:                     "quiz-copy-1",
		Title:                  "Seminar intro",
		TimePerQuestionSeconds: 25,
		SpeedBonusEnabled:      true,
		Questions: []session.QuizQuestionSnapshot{
			{
				Position:         1,
				SourceQuestionID: "q-source-1",
				Type:             "SINGLE_CHOICE",
				Text:             "What is 2+2?",
				Options: []session.QuizOptionSnapshot{
					{ID: "opt-a", Text: "4", IsCorrect: true},
					{ID: "opt-b", Text: "5", IsCorrect: false},
				},
			},
			{
				Position:         2,
				SourceQuestionID: "q-source-2",
				Type:             "TRUE_FALSE",
				Text:             "Sky is blue",
				Options: []session.QuizOptionSnapshot{
					{ID: "yes", Text: "True", IsCorrect: true},
					{ID: "no", Text: "False", IsCorrect: false},
				},
			},
		},
	}
}

func TestSaveQuizCopyMatchesTitleOrderOptionsAndSettings(t *testing.T) {
	pool := requirePostgres(t)
	repo := NewRepository(pool)
	bank := &fakeQuizBank{quiz: sampleQuiz()}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	saved, err := session.SaveQuizCopy(ctx, bank, repo, "prof-1", "quiz-copy-1", "COPY21")
	if err != nil {
		t.Fatalf("save quiz copy: %v", err)
	}
	t.Cleanup(func() {
		cleanupCtx, cleanupCancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cleanupCancel()
		_, _ = pool.Exec(cleanupCtx, `DELETE FROM sessions WHERE id = $1`, saved.ID)
	})

	loaded, err := repo.GetByID(ctx, saved.ID)
	if err != nil {
		t.Fatalf("load saved copy: %v", err)
	}

	if loaded.Title != "Seminar intro" {
		t.Errorf("expected title Seminar intro, got %q", loaded.Title)
	}
	if loaded.SourceQuizID != "quiz-copy-1" {
		t.Errorf("expected source quiz quiz-copy-1, got %s", loaded.SourceQuizID)
	}
	if loaded.OwnerID != "prof-1" {
		t.Errorf("expected owner prof-1, got %s", loaded.OwnerID)
	}
	if loaded.TimePerQuestionSeconds != 25 {
		t.Errorf("expected time_per_question_seconds 25, got %d", loaded.TimePerQuestionSeconds)
	}
	if !loaded.SpeedBonusEnabled {
		t.Error("expected speed_bonus_enabled to be stored")
	}
	if loaded.State != session.StateLobby {
		t.Errorf("expected lobby, got %s", loaded.State)
	}
	if len(loaded.Questions) != 2 {
		t.Fatalf("expected 2 questions, got %d", len(loaded.Questions))
	}

	first := loaded.Questions[0]
	if first.Position != 1 || first.SourceQuestionID != "q-source-1" {
		t.Errorf("unexpected first question order: %+v", first)
	}
	if first.Type != "SINGLE_CHOICE" || first.Text != "What is 2+2?" {
		t.Errorf("unexpected first question copy: %+v", first)
	}
	if len(first.Options) != 2 {
		t.Fatalf("expected 2 options on first question, got %d", len(first.Options))
	}
	if first.Options[0].SourceOptionID != "opt-a" || first.Options[0].Text != "4" || !first.Options[0].IsCorrect {
		t.Errorf("unexpected first option: %+v", first.Options[0])
	}
	if first.Options[1].SourceOptionID != "opt-b" || first.Options[1].IsCorrect {
		t.Errorf("unexpected second option: %+v", first.Options[1])
	}

	second := loaded.Questions[1]
	if second.Position != 2 || second.Type != "TRUE_FALSE" || second.Text != "Sky is blue" {
		t.Errorf("unexpected second question copy: %+v", second)
	}
	if second.Options[0].SourceOptionID != "yes" || !second.Options[0].IsCorrect {
		t.Errorf("unexpected true/false options: %+v", second.Options)
	}
}
