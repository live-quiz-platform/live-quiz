package grpcserver

import (
	"context"
	"errors"
	"io"
	"testing"
	"time"

	sessionv1 "github.com/live-quiz-platform/live-quiz/services/session/api/session/v1"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestOwnerWatchSessionReceivesLobbySnapshot(t *testing.T) {
	client := startSessionClient(t, professorUser(), sampleQuiz())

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

	event, err := stream.Recv()
	if err != nil {
		t.Fatalf("receive snapshot: %v", err)
	}
	if event.GetType() != sessionv1.SessionEventType_SESSION_EVENT_TYPE_SNAPSHOT {
		t.Fatalf("expected snapshot event, got %s", event.GetType())
	}
	if event.GetSessionId() != created.GetSessionId() {
		t.Fatalf("expected session id %s, got %s", created.GetSessionId(), event.GetSessionId())
	}
	if event.GetState() != sessionv1.SessionState_SESSION_STATE_LOBBY {
		t.Fatalf("expected lobby, got %s", event.GetState())
	}
	if event.GetJoinCode() != created.GetJoinCode() {
		t.Fatalf("expected join code %s, got %s", created.GetJoinCode(), event.GetJoinCode())
	}
	if len(event.GetParticipants()) != 0 {
		t.Fatalf("expected empty participants, got %d", len(event.GetParticipants()))
	}

	waitCtx, waitCancel := context.WithTimeout(ctx, 300*time.Millisecond)
	defer waitCancel()
	_, err = recvWatchEvent(waitCtx, stream)
	if errors.Is(err, io.EOF) {
		t.Fatal("WatchSession closed after the snapshot; stream must stay open")
	}
	if !errors.Is(err, context.DeadlineExceeded) && status.Code(err) != codes.DeadlineExceeded {
		t.Fatalf("expected stream to stay open after snapshot, got %v", err)
	}
}

func recvWatchEvent(ctx context.Context, stream sessionv1.SessionService_WatchSessionClient) (*sessionv1.SessionEvent, error) {
	type result struct {
		event *sessionv1.SessionEvent
		err   error
	}
	done := make(chan result, 1)
	go func() {
		event, err := stream.Recv()
		done <- result{event: event, err: err}
	}()

	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case item := <-done:
		return item.event, item.err
	}
}
