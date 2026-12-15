package grpcserver

import (
	"context"
	"testing"
	"time"

	sessionv1 "github.com/live-quiz-platform/live-quiz/services/session/api/session/v1"
)

func TestGetSessionOpenQuestionUsesPublicProjection(t *testing.T) {
	client := startJoinClient(t, nil, nil)
	created := createLobbySession(t, client)
	joinStudent(t, client, created.GetJoinCode())

	ownerCtx, ownerCancel := context.WithTimeout(callerContext("prof-1", "professor"), 5*time.Second)
	defer ownerCancel()
	if _, err := client.StartSession(ownerCtx, &sessionv1.StartSessionRequest{SessionId: created.GetSessionId()}); err != nil {
		t.Fatalf("StartSession: %v", err)
	}

	got, err := client.GetSession(ownerCtx, &sessionv1.GetSessionRequest{SessionId: created.GetSessionId()})
	if err != nil {
		t.Fatalf("GetSession: %v", err)
	}
	if got.GetState() != sessionv1.SessionState_SESSION_STATE_QUESTION_OPEN {
		t.Fatalf("expected question_open, got %s", got.GetState())
	}
	assertPublicQuestion(t, got.GetQuestion())
	assertPublicQuestionSchema(t, got.GetQuestion())
}
