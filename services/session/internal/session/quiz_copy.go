package session

import (
	"context"
	"fmt"
)

type QuizSnapshot struct {
	ID                     string
	Title                  string
	TimePerQuestionSeconds int
	SpeedBonusEnabled      bool
	Questions              []QuizQuestionSnapshot
}

type QuizQuestionSnapshot struct {
	Position         int
	SourceQuestionID string
	Type             string
	Text             string
	Options          []QuizOptionSnapshot
}

type QuizOptionSnapshot struct {
	ID        string
	Text      string
	IsCorrect bool
}

type QuizSource interface {
	GetQuiz(ctx context.Context, professorID, quizID string) (QuizSnapshot, error)
}

type SessionSaver interface {
	Save(ctx context.Context, item Session) (Session, error)
}

func SaveQuizCopy(
	ctx context.Context,
	source QuizSource,
	saver SessionSaver,
	ownerID string,
	quizID string,
	joinCode string,
) (Session, error) {
	if source == nil {
		return Session{}, fmt.Errorf("quiz source is required")
	}
	if saver == nil {
		return Session{}, fmt.Errorf("session saver is required")
	}

	quiz, err := source.GetQuiz(ctx, ownerID, quizID)
	if err != nil {
		return Session{}, err
	}

	item := Session{
		OwnerID:                ownerID,
		SourceQuizID:           quizID,
		Title:                  quiz.Title,
		JoinCode:               joinCode,
		State:                  StateLobby,
		TimePerQuestionSeconds: quiz.TimePerQuestionSeconds,
		SpeedBonusEnabled:      quiz.SpeedBonusEnabled,
		Questions:              copyQuestions(quiz.Questions),
	}

	saved, err := saver.Save(ctx, item)
	if err != nil {
		return Session{}, fmt.Errorf("save quiz copy: %w", err)
	}

	return saved, nil
}

func copyQuestions(questions []QuizQuestionSnapshot) []Question {
	copied := make([]Question, 0, len(questions))
	for _, question := range questions {
		item := Question{
			Position:         question.Position,
			SourceQuestionID: question.SourceQuestionID,
			Type:             question.Type,
			Text:             question.Text,
			Options:          make([]Option, 0, len(question.Options)),
		}
		for index, option := range question.Options {
			item.Options = append(item.Options, Option{
				SourceOptionID: option.ID,
				Position:       index + 1,
				Text:           option.Text,
				IsCorrect:      option.IsCorrect,
			})
		}
		copied = append(copied, item)
	}
	return copied
}
