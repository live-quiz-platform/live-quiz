package session

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/live-quiz-platform/live-quiz/services/session/internal/identity"
)

const (
	RoleProfessor = "professor"
	RoleStudent   = "student"
)

var (
	ErrPermissionDenied   = status.Error(codes.PermissionDenied, "permission denied")
	ErrFailedPrecondition = status.Error(codes.FailedPrecondition, "failed precondition")
	ErrQuizNotFound       = status.Error(codes.NotFound, "quiz not found")
	ErrSessionNotFound    = status.Error(codes.NotFound, "session not found")
	ErrEmptyQuiz          = status.Error(codes.FailedPrecondition, "quiz has no questions")
	ErrInactiveCaller     = status.Error(codes.FailedPrecondition, "caller is inactive")
	ErrSessionFinished    = status.Error(codes.FailedPrecondition, "session is finished")
)

type UserLookup interface {
	GetUser(ctx context.Context, userID string) (identity.User, error)
}

type SessionStore interface {
	SessionSaver
	JoinCodeStore
	ParticipantStore
	GetByID(ctx context.Context, sessionID string) (Session, error)
	GetByJoinCode(ctx context.Context, code string) (Session, error)
	HasConnectedParticipant(ctx context.Context, sessionID string) (bool, error)
	OpenFirstQuestion(ctx context.Context, sessionID string, deadline time.Time) (Session, error)
	OpenNextQuestion(ctx context.Context, sessionID string, currentPosition int, nextPosition int, deadline time.Time) (Session, error)
	CloseCurrentQuestion(ctx context.Context, sessionID string) (Session, error)
	CloseDueQuestion(ctx context.Context, sessionID string, now time.Time) (Session, error)
	ListDueOpenSessions(ctx context.Context, now time.Time) ([]Session, error)
	SaveAnswer(ctx context.Context, answer Answer) error
	CountAnswersForQuestion(ctx context.Context, sessionID string, questionPosition int) (int, error)
	CountConnectedParticipants(ctx context.Context, sessionID string) (int, error)
	FinishSession(ctx context.Context, sessionID string) (Session, error)
}

type ParticipantStore interface {
	SaveParticipant(ctx context.Context, sessionID string, participant Participant) error
	ListParticipants(ctx context.Context, sessionID string) ([]Participant, error)
	HasParticipant(ctx context.Context, sessionID, userID string) (bool, error)
	ListRanking(ctx context.Context, sessionID string) ([]RankingEntry, error)
}

type randomJoinCodeSource struct{}

func (randomJoinCodeSource) Next() (string, error) {
	return GenerateJoinCode()
}

func CreateSession(
	ctx context.Context,
	users UserLookup,
	quizzes QuizSource,
	store SessionStore,
	userID string,
	role string,
	quizID string,
) (Session, error) {
	return CreateSessionWithCodes(
		ctx,
		users,
		quizzes,
		store,
		randomJoinCodeSource{},
		userID,
		role,
		quizID,
	)
}

func CreateSessionWithCodes(
	ctx context.Context,
	users UserLookup,
	quizzes QuizSource,
	store SessionStore,
	joinCodes JoinCodeSource,
	userID string,
	role string,
	quizID string,
) (Session, error) {
	if err := requireProfessor(role); err != nil {
		return Session{}, err
	}
	if userID == "" {
		return Session{}, ErrPermissionDenied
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

	if joinCodes == nil {
		joinCodes = randomJoinCodeSource{}
	}

	joinCode, err := AllocateJoinCode(ctx, joinCodes, store)
	if err != nil {
		return Session{}, fmt.Errorf("allocate join code: %w", err)
	}

	saved, err := SaveQuizCopy(ctx, quizSource{quiz: quiz}, store, userID, quizID, joinCode)
	if err != nil {
		return Session{}, err
	}

	return saved, nil
}

func GetSession(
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

	return item, nil
}

func requireProfessor(role string) error {
	if role != RoleProfessor {
		return ErrPermissionDenied
	}
	return nil
}

type quizSource struct {
	quiz QuizSnapshot
}

func (s quizSource) GetQuiz(context.Context, string, string) (QuizSnapshot, error) {
	return s.quiz, nil
}
