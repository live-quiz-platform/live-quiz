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
	ErrAlreadyJoined    = status.Error(codes.FailedPrecondition, "participant already joined")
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
) (Session, Participant, error) {
	if role != RoleStudent || userID == "" {
		return Session{}, Participant{}, ErrPermissionDenied
	}
	if !ValidJoinCode(code) {
		return Session{}, Participant{}, ErrJoinCodeNotFound
	}

	item, err := store.GetByJoinCode(ctx, code)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return Session{}, Participant{}, ErrJoinCodeNotFound
		}
		return Session{}, Participant{}, err
	}
	if item.State == StateFinished {
		return Session{}, Participant{}, ErrSessionFinished
	}
	if item.State != StateLobby {
		return Session{}, Participant{}, ErrSessionNotLobby
	}

	user, err := users.GetUser(ctx, userID)
	if err != nil {
		if status.Code(err) == codes.NotFound || status.Code(err) == codes.InvalidArgument {
			return Session{}, Participant{}, ErrFailedPrecondition
		}
		return Session{}, Participant{}, err
	}
	if !user.IsActive {
		return Session{}, Participant{}, ErrInactiveCaller
	}

	participant := Participant{
		UserID:      user.UserID,
		DisplayName: user.DisplayName,
		Connected:   true,
	}
	if participant.UserID == "" {
		participant.UserID = userID
	}
	if err := store.SaveParticipant(ctx, item.ID, participant); err != nil {
		return Session{}, Participant{}, err
	}

	return item, participant, nil
}

func SetPresence(
	ctx context.Context,
	store SessionStore,
	userID string,
	role string,
	sessionID string,
	connected bool,
) (Session, bool, error) {
	if role != RoleStudent || userID == "" {
		return Session{}, false, ErrPermissionDenied
	}

	item, err := store.GetByID(ctx, sessionID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return Session{}, false, ErrSessionNotFound
		}
		return Session{}, false, err
	}
	if item.State == StateFinished {
		return Session{}, false, ErrSessionFinished
	}

	joined, err := store.HasParticipant(ctx, item.ID, userID)
	if err != nil {
		return Session{}, false, err
	}
	if !joined {
		return Session{}, false, ErrPermissionDenied
	}

	changed, err := store.SetParticipantConnected(ctx, item.ID, userID, connected)
	if err != nil {
		return Session{}, false, err
	}
	return item, changed, nil
}
