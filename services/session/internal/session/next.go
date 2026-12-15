package session

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

var ErrQuestionStillOpen = status.Error(codes.FailedPrecondition, "current question is still open")

func NextQuestion(
	ctx context.Context,
	store SessionStore,
	userID string,
	role string,
	sessionID string,
	now time.Time,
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
	if item.State == StateFinished {
		return Session{}, ErrSessionFinished
	}
	if item.State == StateQuestionOpen {
		return Session{}, ErrQuestionStillOpen
	}
	if item.State != StateQuestionClosed || item.CurrentQuestionPosition == nil {
		return Session{}, ErrQuestionStillOpen
	}

	nextPosition, ok := nextQuestionPosition(item)
	if !ok {
		return item, nil
	}

	deadline := now.UTC().Add(time.Duration(item.TimePerQuestionSeconds) * time.Second)
	if _, err := store.OpenNextQuestion(ctx, item.ID, *item.CurrentQuestionPosition, nextPosition, deadline); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return Session{}, ErrQuestionStillOpen
		}
		return Session{}, err
	}

	opened, err := store.GetByID(ctx, item.ID)
	if err != nil {
		return Session{}, err
	}
	return opened, nil
}

func nextQuestionPosition(item Session) (int, bool) {
	if item.CurrentQuestionPosition == nil {
		return 0, false
	}

	current := *item.CurrentQuestionPosition
	for _, question := range item.Questions {
		if question.Position == current+1 {
			return question.Position, true
		}
	}
	return 0, false
}
