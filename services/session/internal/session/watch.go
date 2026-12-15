package session

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
)

func SessionForWatch(
	ctx context.Context,
	store SessionStore,
	userID string,
	role string,
	sessionID string,
) (Session, error) {
	if userID == "" || role == "" {
		return Session{}, ErrPermissionDenied
	}

	item, err := store.GetByID(ctx, sessionID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return Session{}, ErrSessionNotFound
		}
		return Session{}, err
	}

	if role == RoleProfessor && item.OwnerID == userID {
		return item, nil
	}
	if role == RoleStudent {
		joined, err := store.HasParticipant(ctx, item.ID, userID)
		if err != nil {
			return Session{}, err
		}
		if joined {
			return item, nil
		}
	}

	return Session{}, ErrPermissionDenied
}
