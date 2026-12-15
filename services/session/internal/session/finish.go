package session

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

var ErrSessionNotReadyToFinish = status.Error(codes.FailedPrecondition, "session is not ready to finish")

func FinishSession(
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
	if !lastQuestionClosed(item) {
		return Session{}, ErrSessionNotReadyToFinish
	}

	finished, err := store.FinishSession(ctx, item.ID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return Session{}, ErrSessionNotReadyToFinish
		}
		return Session{}, err
	}
	return finished, nil
}

func lastQuestionClosed(item Session) bool {
	if item.State != StateQuestionClosed || item.CurrentQuestionPosition == nil || len(item.Questions) == 0 {
		return false
	}

	last := item.Questions[0].Position
	for _, question := range item.Questions[1:] {
		if question.Position > last {
			last = question.Position
		}
	}
	return *item.CurrentQuestionPosition == last
}
