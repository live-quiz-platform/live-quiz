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
	ErrNoConnectedParticipant = status.Error(codes.FailedPrecondition, "no connected participant")
	ErrStartNotLobby          = status.Error(codes.FailedPrecondition, "session is not in lobby")
)

func StartSession(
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
	if item.State == StateFinished {
		return Session{}, ErrSessionFinished
	}
	if item.State != StateLobby {
		return Session{}, ErrStartNotLobby
	}

	connected, err := store.HasConnectedParticipant(ctx, item.ID)
	if err != nil {
		return Session{}, err
	}
	if !connected {
		return Session{}, ErrNoConnectedParticipant
	}

	deadline := time.Now().UTC().Add(time.Duration(item.TimePerQuestionSeconds) * time.Second)
	if _, err := store.OpenFirstQuestion(ctx, item.ID, deadline); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return Session{}, ErrStartNotLobby
		}
		return Session{}, err
	}

	opened, err := store.GetByID(ctx, item.ID)
	if err != nil {
		return Session{}, err
	}
	return opened, nil
}
