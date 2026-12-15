package session

import (
	"context"
	"errors"
	"strings"

	"github.com/jackc/pgx/v5"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

var (
	ErrJoinCodeNotFound = status.Error(codes.NotFound, "join code not found")
	ErrSessionNotLobby  = status.Error(codes.FailedPrecondition, "session is not in lobby")
)

func ValidJoinCode(code string) bool {
	if len(code) != JoinCodeLength {
		return false
	}
	for _, char := range code {
		if !strings.ContainsRune(JoinCodeAlphabet, char) {
			return false
		}
	}
	return true
}

func JoinSession(
	ctx context.Context,
	users UserLookup,
	store SessionStore,
	userID string,
	role string,
	code string,
) (Session, error) {
	if role != RoleStudent || userID == "" {
		return Session{}, ErrPermissionDenied
	}
	if !ValidJoinCode(code) {
		return Session{}, ErrJoinCodeNotFound
	}

	item, err := store.GetByJoinCode(ctx, code)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return Session{}, ErrJoinCodeNotFound
		}
		return Session{}, err
	}
	if item.State != StateLobby {
		return Session{}, ErrSessionNotLobby
	}

	user, err := users.GetUser(ctx, userID)
	if err != nil {
		if status.Code(err) == codes.NotFound || status.Code(err) == codes.InvalidArgument {
			return Session{}, ErrFailedPrecondition
		}
		return Session{}, err
	}
	if !user.IsActive {
		return Session{}, ErrInactiveCaller
	}

	return item, nil
}
