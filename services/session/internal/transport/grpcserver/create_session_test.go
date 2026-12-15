package grpcserver

import (
	"context"
	"net"
	"strings"
	"testing"
	"time"

	identityv1 "github.com/live-quiz-platform/live-quiz/services/session/api/identity/v1"
	questionbankv1 "github.com/live-quiz-platform/live-quiz/services/session/api/question_bank/v1"
	quizv1 "github.com/live-quiz-platform/live-quiz/services/session/api/quiz/v1"
	sessionv1 "github.com/live-quiz-platform/live-quiz/services/session/api/session/v1"
	"github.com/live-quiz-platform/live-quiz/services/session/internal/config"
	"github.com/live-quiz-platform/live-quiz/services/session/internal/database"
	"github.com/live-quiz-platform/live-quiz/services/session/internal/identity"
	"github.com/live-quiz-platform/live-quiz/services/session/internal/quizbank"
	"github.com/live-quiz-platform/live-quiz/services/session/internal/session"
	"github.com/live-quiz-platform/live-quiz/services/session/internal/session/postgres"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
	"google.golang.org/grpc/test/bufconn"
)

func errUserNotFound() error {
	return status.Error(codes.NotFound, "user not found")
}

func errQuizNotFound() error {
	return status.Error(codes.NotFound, "quiz not found")
}

const bufSize = 1024 * 1024

type fakeIdentityServer struct {
	identityv1.UnimplementedIdentityServiceServer
	user    *identityv1.GetUserResponse
	users   map[string]*identityv1.GetUserResponse
	err     error
	failFor map[string]error
}

func (s *fakeIdentityServer) GetUser(
	_ context.Context,
	req *identityv1.GetUserRequest,
) (*identityv1.GetUserResponse, error) {
	if err := s.failFor[req.GetUserId()]; err != nil {
		return nil, err
	}
	if s.err != nil {
		return nil, s.err
	}
	if s.users != nil {
		user, ok := s.users[req.GetUserId()]
		if !ok {
			return nil, errUserNotFound()
		}
		return user, nil
	}
	if s.user == nil || s.user.GetUserId() != req.GetUserId() {
		return nil, errUserNotFound()
	}
	return s.user, nil
}

type fakeQuizServer struct {
	quizv1.UnimplementedQuizServiceServer
	quiz *quizv1.Quiz
}

func (s *fakeQuizServer) GetQuiz(
	_ context.Context,
	req *quizv1.GetQuizRequest,
) (*quizv1.GetQuizResponse, error) {
	if s.quiz == nil || s.quiz.GetId() != req.GetId() {
		return nil, errQuizNotFound()
	}
	return &quizv1.GetQuizResponse{Quiz: s.quiz}, nil
}

func sampleQuiz() *quizv1.Quiz {
	return &quizv1.Quiz{
		Id:      "quiz-1",
		OwnerId: "prof-1",
		Title:   "Seminar quiz",
		Settings: &quizv1.QuizSettings{
			TimePerQuestionSeconds: 20,
			SpeedBonusEnabled:      true,
		},
		Questions: []*quizv1.QuizQuestion{
			{
				Position:         1,
				SourceQuestionId: "q-1",
				Type:             questionbankv1.QuestionType_QUESTION_TYPE_SINGLE_CHOICE,
				Text:             "What is 2+2?",
				Options: []*questionbankv1.AnswerOption{
					{Id: "opt-a", Text: "4", IsCorrect: true},
					{Id: "opt-b", Text: "5", IsCorrect: false},
				},
			},
		},
	}
}

func professorUser() *identityv1.GetUserResponse {
	return &identityv1.GetUserResponse{
		UserId:      "prof-1",
		DisplayName: "Prof Test",
		Role:        "professor",
		IsActive:    true,
	}
}

func startSessionClient(
	t *testing.T,
	user *identityv1.GetUserResponse,
	quiz *quizv1.Quiz,
) sessionv1.SessionServiceClient {
	t.Helper()
	client, _ := startSessionServer(t, user, quiz)
	return client
}

func startSessionServer(
	t *testing.T,
	user *identityv1.GetUserResponse,
	quiz *quizv1.Quiz,
) (sessionv1.SessionServiceClient, *Server) {
	t.Helper()
	return startSessionServerWithIdentity(t, &fakeIdentityServer{user: user}, quiz)
}

func startSessionServerWithIdentity(
	t *testing.T,
	identityServer *fakeIdentityServer,
	quiz *quizv1.Quiz,
) (sessionv1.SessionServiceClient, *Server) {
	t.Helper()

	cfg, err := config.Load()
	if err != nil {
		t.Skip("PostgreSQL environment variables are not configured")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	pool, err := database.NewPostgresPool(ctx, cfg.Postgres)
	if err != nil {
		t.Fatalf("connect to PostgreSQL: %v", err)
	}
	t.Cleanup(pool.Close)

	identityConn := dialBufconn(t, func(server *grpc.Server) {
		identityv1.RegisterIdentityServiceServer(server, identityServer)
	})
	quizConn := dialBufconn(t, func(server *grpc.Server) {
		quizv1.RegisterQuizServiceServer(server, &fakeQuizServer{quiz: quiz})
	})

	sessionServer := NewServer(
		identity.NewClient(identityConn),
		quizbank.NewClient(quizConn),
		postgres.NewRepository(pool),
	)

	listener := bufconn.Listen(bufSize)
	grpcServer := grpc.NewServer(
		grpc.UnaryInterceptor(IdentityInterceptor),
		grpc.StreamInterceptor(StreamIdentityInterceptor),
	)
	sessionv1.RegisterSessionServiceServer(grpcServer, sessionServer)
	go func() {
		_ = grpcServer.Serve(listener)
	}()
	t.Cleanup(grpcServer.Stop)

	dialCtx, dialCancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer dialCancel()

	connection, err := grpc.DialContext(
		dialCtx,
		"bufnet",
		grpc.WithContextDialer(func(context.Context, string) (net.Conn, error) {
			return listener.Dial()
		}),
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithBlock(),
	)
	if err != nil {
		t.Fatalf("dial session server: %v", err)
	}
	t.Cleanup(func() {
		_ = connection.Close()
	})

	return sessionv1.NewSessionServiceClient(connection), sessionServer
}

func dialBufconn(t *testing.T, register func(*grpc.Server)) *grpc.ClientConn {
	t.Helper()

	listener := bufconn.Listen(bufSize)
	server := grpc.NewServer()
	register(server)
	go func() {
		_ = server.Serve(listener)
	}()
	t.Cleanup(server.Stop)

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	connection, err := grpc.DialContext(
		ctx,
		"bufnet",
		grpc.WithContextDialer(func(context.Context, string) (net.Conn, error) {
			return listener.Dial()
		}),
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithBlock(),
	)
	if err != nil {
		t.Fatalf("dial fake dependency: %v", err)
	}
	t.Cleanup(func() {
		_ = connection.Close()
	})
	return connection
}

func callerContext(userID, role string) context.Context {
	return metadata.NewOutgoingContext(
		context.Background(),
		metadata.Pairs("x-user-id", userID, "x-user-role", role),
	)
}

func TestProfessorCreateSessionReturnsLobbyAndJoinCode(t *testing.T) {
	client := startSessionClient(t, professorUser(), sampleQuiz())

	ctx, cancel := context.WithTimeout(callerContext("prof-1", "professor"), 5*time.Second)
	defer cancel()

	response, err := client.CreateSession(ctx, &sessionv1.CreateSessionRequest{QuizId: "quiz-1"})
	if err != nil {
		t.Fatalf("CreateSession: %v", err)
	}

	if response.GetSessionId() == "" {
		t.Fatal("expected session id")
	}
	if response.GetState() != sessionv1.SessionState_SESSION_STATE_LOBBY {
		t.Fatalf("expected lobby, got %s", response.GetState())
	}
	code := response.GetJoinCode()
	if len(code) != session.JoinCodeLength {
		t.Fatalf("expected 6-character join code, got %q", code)
	}
	for _, char := range code {
		if !strings.ContainsRune(session.JoinCodeAlphabet, char) {
			t.Fatalf("join code %q uses character %q outside the alphabet", code, string(char))
		}
	}
}
