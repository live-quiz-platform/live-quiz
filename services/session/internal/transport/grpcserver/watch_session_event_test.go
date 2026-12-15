package grpcserver

import (
	"context"
	"testing"
	"time"

	sessionv1 "github.com/live-quiz-platform/live-quiz/services/session/api/session/v1"
	"github.com/live-quiz-platform/live-quiz/services/session/internal/session"
)

func TestWatchSessionReceivesLaterStateEvent(t *testing.T) {
	client, server := startSessionServer(t, professorUser(), sampleQuiz())

	ctx, cancel := context.WithTimeout(callerContext("prof-1", "professor"), 5*time.Second)
	defer cancel()

	created, err := client.CreateSession(ctx, &sessionv1.CreateSessionRequest{QuizId: "quiz-1"})
	if err != nil {
		t.Fatalf("CreateSession: %v", err)
	}

	stream, err := client.WatchSession(ctx, &sessionv1.WatchSessionRequest{SessionId: created.GetSessionId()})
	if err != nil {
		t.Fatalf("WatchSession: %v", err)
	}

	snapshot, err := stream.Recv()
	if err != nil {
		t.Fatalf("receive snapshot: %v", err)
	}
	if snapshot.GetType() != sessionv1.SessionEventType_SESSION_EVENT_TYPE_SNAPSHOT {
		t.Fatalf("expected snapshot first, got %s", snapshot.GetType())
	}

	server.PublishSessionEvent(session.Event{
		SessionID: created.GetSessionId(),
		Type:      session.EventStateChanged,
		State:     session.StateQuestionOpen,
		JoinCode:  created.GetJoinCode(),
	})

	event, err := stream.Recv()
	if err != nil {
		t.Fatalf("receive later event: %v", err)
	}
	if event.GetType() != sessionv1.SessionEventType_SESSION_EVENT_TYPE_STATE_CHANGED {
		t.Fatalf("expected state-changed event, got %s", event.GetType())
	}
	if event.GetState() != sessionv1.SessionState_SESSION_STATE_QUESTION_OPEN {
		t.Fatalf("expected question_open, got %s", event.GetState())
	}
	if event.GetSessionId() != created.GetSessionId() {
		t.Fatalf("expected session id %s, got %s", created.GetSessionId(), event.GetSessionId())
	}
}
