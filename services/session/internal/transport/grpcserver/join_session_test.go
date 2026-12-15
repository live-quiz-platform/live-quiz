package grpcserver

import (
	"context"
	"strings"
	"testing"
	"time"

	identityv1 "github.com/live-quiz-platform/live-quiz/services/session/api/identity/v1"
	sessionv1 "github.com/live-quiz-platform/live-quiz/services/session/api/session/v1"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func studentUser(userID string, active bool) *identityv1.GetUserResponse {
	return &identityv1.GetUserResponse{
		UserId:      userID,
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

type joinFixture struct {
	client sessionv1.SessionServiceClient
}

func startJoinServer(
	t *testing.T,
	users map[string]*identityv1.GetUserResponse,
	identityErr error,
) joinFixture {
	t.Helper()

	if len(users) == 0 {
		users = map[string]*identityv1.GetUserResponse{
			"prof-1":    professorUser(),
			"student-1": studentUser("student-1", true),
		}
	}

	client, _ := startSessionServerWithIdentity(t, &fakeIdentityServer{
		users: users,
		err:   identityErr,
	}, sampleQuiz())
	return joinFixture{client: client}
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
