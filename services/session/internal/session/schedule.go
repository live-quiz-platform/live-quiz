package session

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

var (
	ErrScheduledAtNotFuture = status.Error(codes.FailedPrecondition, "scheduled_at must be in the future")
	ErrNotScheduled         = status.Error(codes.FailedPrecondition, "session is not scheduled")
)

func ScheduleSession(
	ctx context.Context,
	users UserLookup,
	quizzes QuizSource,
	store SessionStore,
	userID string,
	role string,
	quizID string,
	courseID string,
	scheduledAt time.Time,
	now time.Time,
) (Session, error) {
	if err := requireProfessor(role); err != nil {
		return Session{}, err
	}
	if userID == "" {
		return Session{}, ErrPermissionDenied
	}
	if !scheduledAt.UTC().After(now.UTC()) {
		return Session{}, ErrScheduledAtNotFuture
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

	quiz, err := quizzes.GetQuiz(ctx, userID, quizID)
	if err != nil {
		if status.Code(err) == codes.NotFound {
			return Session{}, ErrQuizNotFound
		}
		return Session{}, err
	}
	if len(quiz.Questions) == 0 {
		return Session{}, ErrEmptyQuiz
	}

	at := scheduledAt.UTC()
	item := Session{
		OwnerID:                userID,
		SourceQuizID:           quizID,
		Title:                  quiz.Title,
		State:                  StateScheduled,
		TimePerQuestionSeconds: quiz.TimePerQuestionSeconds,
		SpeedBonusEnabled:      quiz.SpeedBonusEnabled,
		ScheduledAt:            &at,
		CourseID:               courseID,
		Questions:              copyQuestions(quiz.Questions),
	}

	saved, err := store.Save(ctx, item)
	if err != nil {
		return Session{}, fmt.Errorf("save scheduled session: %w", err)
	}
	return saved, nil
}

func OpenLobby(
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
	if item.State != StateScheduled {
		return Session{}, ErrNotScheduled
	}

	joinCode, err := AllocateJoinCode(ctx, randomJoinCodeSource{}, store)
	if err != nil {
		return Session{}, fmt.Errorf("allocate join code: %w", err)
	}

	opened, err := store.OpenLobby(ctx, item.ID, joinCode)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return Session{}, ErrNotScheduled
		}
		return Session{}, err
	}
	return opened, nil
}

func ListScheduledSessions(
	ctx context.Context,
	store SessionStore,
	userID string,
	role string,
	courseID string,
) ([]Session, error) {
	if err := requireProfessor(role); err != nil {
		return nil, err
	}
	if userID == "" {
		return nil, ErrPermissionDenied
	}

	ownerID := userID
	if courseID != "" {
		ownerID = ""
	}
	return store.ListScheduled(ctx, ownerID, courseID)
}
