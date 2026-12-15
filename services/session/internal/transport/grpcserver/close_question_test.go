package grpcserver

import (
	"context"
	"testing"
	"time"

	sessionv1 "github.com/live-quiz-platform/live-quiz/services/session/api/session/v1"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestOwnerCloseQuestionBeforeDeadline(t *testing.T) {
	client := startJoinClient(t, nil, nil)
	created := openStartedSession(t, client)

	studentCtx, studentCancel := context.WithTimeout(callerContext("student-1", "student"), 5*time.Second)
	defer studentCancel()
	_, err := client.CloseQuestion(studentCtx, &sessionv1.CloseQuestionRequest{SessionId: created.GetSessionId()})
	if status.Code(err) != codes.PermissionDenied {
		t.Fatalf("student close code = %v, want PermissionDenied", status.Code(err))
	}

	ownerCtx, ownerCancel := context.WithTimeout(callerContext("prof-1", "professor"), 5*time.Second)
	defer ownerCancel()
	closed, err := client.CloseQuestion(ownerCtx, &sessionv1.CloseQuestionRequest{SessionId: created.GetSessionId()})
	if err != nil {
		t.Fatalf("CloseQuestion: %v", err)
	}
	if closed.GetState() != sessionv1.SessionState_SESSION_STATE_QUESTION_CLOSED {
		t.Fatalf("expected question_closed, got %s", closed.GetState())
	}

	got, err := client.GetSession(ownerCtx, &sessionv1.GetSessionRequest{SessionId: created.GetSessionId()})
	if err != nil {
		t.Fatalf("GetSession: %v", err)
	}
	if got.GetState() != sessionv1.SessionState_SESSION_STATE_QUESTION_CLOSED {
		t.Fatalf("expected persisted question_closed, got %s", got.GetState())
	}

	_, err = client.CloseQuestion(ownerCtx, &sessionv1.CloseQuestionRequest{SessionId: created.GetSessionId()})
	if status.Code(err) != codes.FailedPrecondition {
		t.Fatalf("second close code = %v, want FailedPrecondition", status.Code(err))
	}
}

func TestCloseQuestionOutsideOpenQuestionIsFailedPrecondition(t *testing.T) {
	client := startJoinClient(t, nil, nil)
	created := createLobbySession(t, client)

	ctx, cancel := context.WithTimeout(callerContext("prof-1", "professor"), 5*time.Second)
	defer cancel()
	_, err := client.CloseQuestion(ctx, &sessionv1.CloseQuestionRequest{SessionId: created.GetSessionId()})
	if status.Code(err) != codes.FailedPrecondition {
		t.Fatalf("close in lobby code = %v, want FailedPrecondition", status.Code(err))
	}
}

func openStartedSession(t *testing.T, client sessionv1.SessionServiceClient) *sessionv1.CreateSessionResponse {
	t.Helper()

	created := createLobbySession(t, client)
	joinStudent(t, client, created.GetJoinCode())

	ctx, cancel := context.WithTimeout(callerContext("prof-1", "professor"), 5*time.Second)
	defer cancel()
	started, err := client.StartSession(ctx, &sessionv1.StartSessionRequest{SessionId: created.GetSessionId()})
	if err != nil {
		t.Fatalf("StartSession: %v", err)
	}
	if started.GetState() != sessionv1.SessionState_SESSION_STATE_QUESTION_OPEN {
		t.Fatalf("expected question_open after start, got %s", started.GetState())
	}
	return created
}
