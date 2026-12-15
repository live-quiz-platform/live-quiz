package grpcserver

import (
	"context"
	"testing"
	"time"

	sessionv1 "github.com/live-quiz-platform/live-quiz/services/session/api/session/v1"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestFinishSessionInLobbyRejected(t *testing.T) {
	client := startJoinClient(t, nil, nil)
	created := createLobbySession(t, client)

	ownerCtx, ownerCancel := context.WithTimeout(callerContext("prof-1", "professor"), 5*time.Second)
	defer ownerCancel()
	_, err := client.FinishSession(ownerCtx, &sessionv1.FinishSessionRequest{SessionId: created.GetSessionId()})
	if status.Code(err) != codes.FailedPrecondition {
		t.Fatalf("finish in lobby code = %v, want FailedPrecondition", status.Code(err))
	}

	got, err := client.GetSession(ownerCtx, &sessionv1.GetSessionRequest{SessionId: created.GetSessionId()})
	if err != nil {
		t.Fatalf("GetSession: %v", err)
	}
	if got.GetState() != sessionv1.SessionState_SESSION_STATE_LOBBY {
		t.Fatalf("lobby finish changed state to %s", got.GetState())
	}
}

func TestFinishSessionBeforeLastQuestionClosedRejected(t *testing.T) {
	client := startTwoQuestionClient(t)
	created := openStartedSession(t, client)

	ownerCtx, ownerCancel := context.WithTimeout(callerContext("prof-1", "professor"), 5*time.Second)
	defer ownerCancel()
	_, err := client.FinishSession(ownerCtx, &sessionv1.FinishSessionRequest{SessionId: created.GetSessionId()})
	if status.Code(err) != codes.FailedPrecondition {
		t.Fatalf("finish while question open code = %v, want FailedPrecondition", status.Code(err))
	}

	got, err := client.GetSession(ownerCtx, &sessionv1.GetSessionRequest{SessionId: created.GetSessionId()})
	if err != nil {
		t.Fatalf("GetSession: %v", err)
	}
	if got.GetState() != sessionv1.SessionState_SESSION_STATE_QUESTION_OPEN {
		t.Fatalf("open question finish changed state to %s", got.GetState())
	}

	if _, err := client.CloseQuestion(ownerCtx, &sessionv1.CloseQuestionRequest{SessionId: created.GetSessionId()}); err != nil {
		t.Fatalf("CloseQuestion: %v", err)
	}
	_, err = client.FinishSession(ownerCtx, &sessionv1.FinishSessionRequest{SessionId: created.GetSessionId()})
	if status.Code(err) != codes.FailedPrecondition {
		t.Fatalf("finish before last question code = %v, want FailedPrecondition", status.Code(err))
	}

	got, err = client.GetSession(ownerCtx, &sessionv1.GetSessionRequest{SessionId: created.GetSessionId()})
	if err != nil {
		t.Fatalf("GetSession after early finish: %v", err)
	}
	if got.GetState() != sessionv1.SessionState_SESSION_STATE_QUESTION_CLOSED {
		t.Fatalf("early finish changed state to %s", got.GetState())
	}
}
