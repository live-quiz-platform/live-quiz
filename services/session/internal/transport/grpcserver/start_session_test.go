package grpcserver

import (
	"context"
	"testing"
	"time"

	sessionv1 "github.com/live-quiz-platform/live-quiz/services/session/api/session/v1"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestStartSessionOutsideLobbyIsFailedPrecondition(t *testing.T) {
	client := startJoinClient(t, nil, nil)
	created := createLobbySession(t, client)
	pool := openTestPool(t)
	joinStudent(t, client, created.GetJoinCode())
	setSessionState(t, pool, created.GetSessionId(), "question_open")

	ctx, cancel := context.WithTimeout(callerContext("prof-1", "professor"), 5*time.Second)
	defer cancel()

	_, err := client.StartSession(ctx, &sessionv1.StartSessionRequest{SessionId: created.GetSessionId()})
	if status.Code(err) != codes.FailedPrecondition {
		t.Fatalf("start outside lobby code = %v, want FailedPrecondition", status.Code(err))
	}
}

func TestStartSessionWithNoConnectedParticipantIsFailedPrecondition(t *testing.T) {
	client := startJoinClient(t, nil, nil)
	created := createLobbySession(t, client)

	ctx, cancel := context.WithTimeout(callerContext("prof-1", "professor"), 5*time.Second)
	defer cancel()

	_, err := client.StartSession(ctx, &sessionv1.StartSessionRequest{SessionId: created.GetSessionId()})
	if status.Code(err) != codes.FailedPrecondition {
		t.Fatalf("start with no connected participant code = %v, want FailedPrecondition", status.Code(err))
	}
}

func TestStudentAndNonOwnerStartSessionArePermissionDenied(t *testing.T) {
	client := startJoinClient(t, nil, nil)
	created := createLobbySession(t, client)
	joinStudent(t, client, created.GetJoinCode())

	studentCtx, studentCancel := context.WithTimeout(callerContext("student-1", "student"), 5*time.Second)
	defer studentCancel()
	_, err := client.StartSession(studentCtx, &sessionv1.StartSessionRequest{SessionId: created.GetSessionId()})
	if status.Code(err) != codes.PermissionDenied {
		t.Fatalf("student StartSession code = %v, want PermissionDenied", status.Code(err))
	}

	otherCtx, otherCancel := context.WithTimeout(callerContext("prof-2", "professor"), 5*time.Second)
	defer otherCancel()
	_, err = client.StartSession(otherCtx, &sessionv1.StartSessionRequest{SessionId: created.GetSessionId()})
	if status.Code(err) != codes.PermissionDenied {
		t.Fatalf("non-owner StartSession code = %v, want PermissionDenied", status.Code(err))
	}
}

func joinStudent(t *testing.T, client sessionv1.SessionServiceClient, code string) {
	t.Helper()
	ctx, cancel := context.WithTimeout(callerContext("student-1", "student"), 5*time.Second)
	defer cancel()
	if _, err := client.JoinSession(ctx, &sessionv1.JoinSessionRequest{Code: code}); err != nil {
		t.Fatalf("JoinSession: %v", err)
	}
}
