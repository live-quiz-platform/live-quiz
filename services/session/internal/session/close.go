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
	now time.Time,
) error {
	if role != RoleStudent {
		return ErrPermissionDenied
	}
	if userID == "" {
		return ErrPermissionDenied
	}

	item, err := store.GetByID(ctx, sessionID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrSessionNotFound
		}
		return err
	}
	if item.DeadlineAt == nil || !now.UTC().Before(item.DeadlineAt.UTC()) {
		return ErrAnswerAfterDeadline
	}

	return status.Error(codes.Unimplemented, "submit answer is not implemented")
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
