package grpcserver

import (
	"context"
	"testing"
	"time"

	sessionv1 "github.com/live-quiz-platform/live-quiz/services/session/api/session/v1"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestJoinedParticipantWatchSessionReceivesLobbySnapshot(t *testing.T) {
	client := startJoinClient(t, nil, nil)
	created := createLobbySession(t, client)

	studentCtx, studentCancel := context.WithTimeout(callerContext("student-1", "student"), 5*time.Second)
	defer studentCancel()
	if _, err := client.JoinSession(studentCtx, &sessionv1.JoinSessionRequest{Code: created.GetJoinCode()}); err != nil {
		t.Fatalf("JoinSession: %v", err)
	}

	stream, err := client.WatchSession(studentCtx, &sessionv1.WatchSessionRequest{SessionId: created.GetSessionId()})
	if err != nil {
		t.Fatalf("joined participant WatchSession: %v", err)
	}

	event, err := stream.Recv()
	if err != nil {
		t.Fatalf("receive snapshot: %v", err)
	}
	if event.GetType() != sessionv1.SessionEventType_SESSION_EVENT_TYPE_SNAPSHOT {
		t.Fatalf("expected snapshot, got %s", event.GetType())
	}
	if event.GetState() != sessionv1.SessionState_SESSION_STATE_LOBBY {
		t.Fatalf("expected lobby, got %s", event.GetState())
	}
	if event.GetSessionId() != created.GetSessionId() {
		t.Fatalf("expected session id %s, got %s", created.GetSessionId(), event.GetSessionId())
	}
}

func TestUnjoinedStudentWatchSessionIsPermissionDenied(t *testing.T) {
	client := startJoinClient(t, nil, nil)
	created := createLobbySession(t, client)

	studentCtx, studentCancel := context.WithTimeout(callerContext("student-1", "student"), 5*time.Second)
	defer studentCancel()

	stream, err := client.WatchSession(studentCtx, &sessionv1.WatchSessionRequest{SessionId: created.GetSessionId()})
	if err != nil {
		if status.Code(err) != codes.PermissionDenied {
			t.Fatalf("unjoined student WatchSession code = %v, want PermissionDenied", status.Code(err))
		}
		return
	}

	_, err = stream.Recv()
	if status.Code(err) != codes.PermissionDenied {
		t.Fatalf("unjoined student WatchSession code = %v, want PermissionDenied", status.Code(err))
	}
}
