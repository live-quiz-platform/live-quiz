package grpcserver

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	identityv1 "github.com/live-quiz-platform/live-quiz/services/session/api/identity/v1"
	sessionv1 "github.com/live-quiz-platform/live-quiz/services/session/api/session/v1"
	"github.com/live-quiz-platform/live-quiz/services/session/internal/config"
	"github.com/live-quiz-platform/live-quiz/services/session/internal/database"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func studentUser(userID string, active bool) *identityv1.GetUserResponse {
	return &identityv1.GetUserResponse{
		UserId:      userID,
		Email:       userID + "@example.com",
		DisplayName: "Student Test",
		Role:        "student",
		IsActive:    active,
	}
}

func startJoinClient(
	t *testing.T,
	users map[string]*identityv1.GetUserResponse,
	identityErr error,
) sessionv1.SessionServiceClient {
	t.Helper()
	return startJoinServer(t, users, identityErr).client
}

func startJoinClientWithClock(t *testing.T) sessionv1.SessionServiceClient {
	t.Helper()

	client, server := startSessionServerWithIdentity(t, &fakeIdentityServer{
		users: map[string]*identityv1.GetUserResponse{
			"prof-1":    professorUser(),
			"student-1": studentUser("student-1", true),
		},
	}, sampleQuiz())

	clockCtx, stopClock := context.WithCancel(context.Background())
	t.Cleanup(stopClock)
	go server.RunDeadlineClock(clockCtx)
	return client
}

type joinFixture struct {
	client sessionv1.SessionServiceClient
}

func startJoinServer(
	t *testing.T,
	users map[string]*identityv1.GetUserResponse,
	identityErr error,
) joinFixture {
	t.Helper()
	return startJoinServerWithFailures(t, users, identityErr, nil)
}

func startJoinServerWithFailures(
	t *testing.T,
	users map[string]*identityv1.GetUserResponse,
	identityErr error,
	failFor map[string]error,
) joinFixture {
	t.Helper()

	if len(users) == 0 {
		users = map[string]*identityv1.GetUserResponse{
			"prof-1":    professorUser(),
			"student-1": studentUser("student-1", true),
		}
	}

	client, _ := startSessionServerWithIdentity(t, &fakeIdentityServer{
		users:   users,
		err:     identityErr,
		failFor: failFor,
	}, sampleQuiz())
	return joinFixture{client: client}
}

func openTestPool(t *testing.T) *pgxpool.Pool {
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
	return pool
}

func setSessionState(t *testing.T, pool *pgxpool.Pool, sessionID, state string) {
	t.Helper()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	tag, err := pool.Exec(ctx, `UPDATE sessions SET state = $1 WHERE id = $2`, state, sessionID)
	if err != nil {
		t.Fatalf("set session state %s: %v", state, err)
	}
	if tag.RowsAffected() != 1 {
		t.Fatalf("set session state %s updated %d rows", state, tag.RowsAffected())
	}
}

func createLobbySession(t *testing.T, client sessionv1.SessionServiceClient) *sessionv1.CreateSessionResponse {
	t.Helper()

	ctx, cancel := context.WithTimeout(callerContext("prof-1", "professor"), 5*time.Second)
	defer cancel()

	created, err := client.CreateSession(ctx, &sessionv1.CreateSessionRequest{QuizId: "quiz-1"})
	if err != nil {
		t.Fatalf("CreateSession: %v", err)
	}
	return created
}

func TestJoinSessionUnknownCodeIsNotFound(t *testing.T) {
	client := startJoinClient(t, nil, nil)

	ctx, cancel := context.WithTimeout(callerContext("student-1", "student"), 5*time.Second)
	defer cancel()

	_, err := client.JoinSession(ctx, &sessionv1.JoinSessionRequest{Code: "ZZZZZZ"})
	if status.Code(err) != codes.NotFound {
		t.Fatalf("unknown code JoinSession code = %v, want NotFound", status.Code(err))
	}
	if !strings.Contains(strings.ToLower(status.Convert(err).Message()), "join code") {
		t.Fatalf("unknown code message should mention the join code, got %q", status.Convert(err).Message())
	}
}

func TestProfessorJoinSessionIsPermissionDenied(t *testing.T) {
	client := startJoinClient(t, nil, nil)
	created := createLobbySession(t, client)

	ctx, cancel := context.WithTimeout(callerContext("prof-1", "professor"), 5*time.Second)
	defer cancel()

	_, err := client.JoinSession(ctx, &sessionv1.JoinSessionRequest{Code: created.GetJoinCode()})
	if status.Code(err) != codes.PermissionDenied {
		t.Fatalf("professor JoinSession code = %v, want PermissionDenied", status.Code(err))
	}
}

func TestJoinSessionInvalidCodeIsNotFound(t *testing.T) {
	client := startJoinClient(t, nil, nil)

	ctx, cancel := context.WithTimeout(callerContext("student-1", "student"), 5*time.Second)
	defer cancel()

	for _, code := range []string{"", "ABC", "000000", "IIIIII"} {
		_, err := client.JoinSession(ctx, &sessionv1.JoinSessionRequest{Code: code})
		if status.Code(err) != codes.NotFound {
			t.Fatalf("invalid code %q JoinSession code = %v, want NotFound", code, status.Code(err))
		}
		if !strings.Contains(strings.ToLower(status.Convert(err).Message()), "join code") {
			t.Fatalf("invalid code %q message should mention the join code, got %q", code, status.Convert(err).Message())
		}
	}
}

func TestJoinSessionNotLobbyIsFailedPrecondition(t *testing.T) {
	client := startJoinClient(t, nil, nil)
	pool := openTestPool(t)

	for _, state := range []string{"question_open", "question_closed", "finished"} {
		created := createLobbySession(t, client)
		setSessionState(t, pool, created.GetSessionId(), state)

		ctx, cancel := context.WithTimeout(callerContext("student-1", "student"), 5*time.Second)
		_, err := client.JoinSession(ctx, &sessionv1.JoinSessionRequest{Code: created.GetJoinCode()})
		cancel()
		if status.Code(err) != codes.FailedPrecondition {
			t.Fatalf("join while %s code = %v, want FailedPrecondition", state, status.Code(err))
		}
		message := strings.ToLower(status.Convert(err).Message())
		if !strings.Contains(message, "lobby") && !strings.Contains(message, state) {
			t.Fatalf("join while %s message should mention lobby or the state, got %q", state, status.Convert(err).Message())
		}
	}
}

func TestInactiveStudentJoinSessionIsFailedPrecondition(t *testing.T) {
	client := startJoinClient(t, map[string]*identityv1.GetUserResponse{
		"prof-1":    professorUser(),
		"student-1": studentUser("student-1", false),
	}, nil)
	created := createLobbySession(t, client)

	ctx, cancel := context.WithTimeout(callerContext("student-1", "student"), 5*time.Second)
	defer cancel()

	_, err := client.JoinSession(ctx, &sessionv1.JoinSessionRequest{Code: created.GetJoinCode()})
	if status.Code(err) != codes.FailedPrecondition {
		t.Fatalf("inactive student JoinSession code = %v, want FailedPrecondition", status.Code(err))
	}
	if !strings.Contains(strings.ToLower(status.Convert(err).Message()), "inactive") {
		t.Fatalf("inactive student message should mention inactive, got %q", status.Convert(err).Message())
	}
}

func TestJoinSessionIdentityUnavailableLeavesNoParticipant(t *testing.T) {
	fixture := startJoinServerWithFailures(t, nil, nil, map[string]error{
		"student-1": status.Error(codes.Unavailable, "identity service is unavailable"),
	})
	created := createLobbySession(t, fixture.client)
	pool := openTestPool(t)

	ctx, cancel := context.WithTimeout(callerContext("student-1", "student"), 5*time.Second)
	defer cancel()

	_, err := fixture.client.JoinSession(ctx, &sessionv1.JoinSessionRequest{Code: created.GetJoinCode()})
	if status.Code(err) != codes.Unavailable {
		t.Fatalf("identity down JoinSession code = %v, want Unavailable", status.Code(err))
	}
	assertNoParticipantRow(t, pool, created.GetSessionId(), "student-1")
}

func assertNoParticipantRow(t *testing.T, pool *pgxpool.Pool, sessionID, userID string) {
	t.Helper()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var tableName *string
	if err := pool.QueryRow(
		ctx,
		`SELECT to_regclass('public.session_participants')::text`,
	).Scan(&tableName); err != nil {
		t.Fatalf("check participant table: %v", err)
	}
	if tableName == nil {
		return
	}

	var count int
	if err := pool.QueryRow(
		ctx,
		`SELECT COUNT(*) FROM session_participants WHERE session_id = $1 AND user_id = $2`,
		sessionID,
		userID,
	).Scan(&count); err != nil {
		t.Fatalf("count participant rows: %v", err)
	}
	if count != 0 {
		t.Fatalf("identity failure left %d participant rows for session %s user %s", count, sessionID, userID)
	}
}
