package session

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

var (
	ErrQuestionNotOpen     = status.Error(codes.FailedPrecondition, "question is not open")
	ErrAnswerAfterDeadline = status.Error(codes.FailedPrecondition, "question deadline has passed")
	ErrInvalidAnswer       = status.Error(codes.FailedPrecondition, "answer options are invalid")
	ErrAlreadyAnswered     = status.Error(codes.FailedPrecondition, "answer already submitted")
)

func CloseQuestion(
	ctx context.Context,
	store SessionStore,
	userID string,
	role string,
	sessionID string,
) (Session, error) {
	if err := requireProfessor(role); err != nil {
		return Session{}, err
	}
	if userID == "" {
		return Session{}, ErrPermissionDenied
	}

	item, err := store.GetByID(ctx, sessionID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return Session{}, ErrSessionNotFound
		}
		return Session{}, err
	}
	if item.OwnerID != userID {
		return Session{}, ErrPermissionDenied
	}
	if item.State != StateQuestionOpen {
		return Session{}, ErrQuestionNotOpen
	}

	closed, err := store.CloseCurrentQuestion(ctx, item.ID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return Session{}, ErrQuestionNotOpen
		}
		return Session{}, err
	}
	return closed, nil
}

func SubmitAnswer(
	ctx context.Context,
	store SessionStore,
	userID string,
	role string,
	sessionID string,
	optionIDs []string,
	now time.Time,
) error {
	if role != RoleStudent {
		return ErrPermissionDenied
	}
	if userID == "" {
		return ErrPermissionDenied
	}

	joined, err := store.HasParticipant(ctx, sessionID, userID)
	if err != nil {
		return err
	}
	if !joined {
		return ErrPermissionDenied
	}

	item, err := store.GetByID(ctx, sessionID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrSessionNotFound
		}
		return err
	}
	if item.State != StateQuestionOpen {
		return ErrQuestionNotOpen
	}
	if item.DeadlineAt == nil || !now.UTC().Before(item.DeadlineAt.UTC()) {
		return ErrAnswerAfterDeadline
	}

	question, ok := currentQuestion(item)
	if !ok {
		return ErrQuestionNotOpen
	}
	if err := validateAnswerOptions(question, optionIDs); err != nil {
		return err
	}

	answerTimeMs := int64(0)
	if item.DeadlineAt != nil {
		remaining := item.DeadlineAt.UTC().Sub(now.UTC())
		configured := time.Duration(item.TimePerQuestionSeconds) * time.Second
		elapsed := configured - remaining
		if elapsed < 0 {
			elapsed = 0
		}
		if elapsed > configured {
			elapsed = configured
		}
		answerTimeMs = elapsed.Milliseconds()
	}

	return store.SaveAnswer(ctx, Answer{
		SessionID:        item.ID,
		QuestionPosition: question.Position,
		UserID:           userID,
		OptionIDs:        optionIDs,
		Score:            scoreAnswer(question, optionIDs),
		AnswerTimeMs:     answerTimeMs,
	})
}

func currentQuestion(item Session) (Question, bool) {
	if item.CurrentQuestionPosition == nil {
		return Question{}, false
	}
	for _, question := range item.Questions {
		if question.Position == *item.CurrentQuestionPosition {
			return question, true
		}
	}
	return Question{}, false
}

func validateAnswerOptions(question Question, optionIDs []string) error {
	allowed := make(map[string]struct{}, len(question.Options))
	for _, option := range question.Options {
		allowed[option.ID] = struct{}{}
	}
	for _, optionID := range optionIDs {
		if _, ok := allowed[optionID]; !ok {
			return ErrInvalidAnswer
		}
	}

	switch question.Type {
	case "SINGLE_CHOICE", "TRUE_FALSE":
		if len(optionIDs) != 1 {
			return ErrInvalidAnswer
		}
	case "MULTIPLE_CHOICE":
		if len(optionIDs) < 1 {
			return ErrInvalidAnswer
		}
	default:
		return ErrInvalidAnswer
	}
	return nil
}

func CloseDueQuestions(ctx context.Context, store SessionStore, now time.Time) ([]Session, error) {
	due, err := store.ListDueOpenSessions(ctx, now.UTC())
	if err != nil {
		return nil, err
	}

	closed := make([]Session, 0, len(due))
	for _, item := range due {
		updated, err := store.CloseDueQuestion(ctx, item.ID, now.UTC())
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				continue
			}
			return closed, err
		}
		closed = append(closed, updated)
	}
	return closed, nil
}
