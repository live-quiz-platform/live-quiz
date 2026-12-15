package grpcserver

import (
	"context"
	"testing"
	"time"

	sessionv1 "github.com/live-quiz-platform/live-quiz/services/session/api/session/v1"
)

func TestProfessorWatchSessionReceivesParticipantJoinedWithoutEmail(t *testing.T) {
	client := startJoinClient(t, nil, nil)
	created := createLobbySession(t, client)

	ownerCtx, ownerCancel := context.WithTimeout(callerContext("prof-1", "professor"), 8*time.Second)
	defer ownerCancel()

	stream, err := client.WatchSession(ownerCtx, &sessionv1.WatchSessionRequest{SessionId: created.GetSessionId()})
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

	studentCtx, studentCancel := context.WithTimeout(callerContext("student-1", "student"), 5*time.Second)
	defer studentCancel()
	if _, err := client.JoinSession(studentCtx, &sessionv1.JoinSessionRequest{Code: created.GetJoinCode()}); err != nil {
		t.Fatalf("JoinSession: %v", err)
	}

	event, err := stream.Recv()
	if err != nil {
		t.Fatalf("receive participant_joined: %v", err)
	}
	if event.GetType() != sessionv1.SessionEventType_SESSION_EVENT_TYPE_PARTICIPANT_JOINED {
		t.Fatalf("expected participant_joined, got %s", event.GetType())
	}
	if event.GetSessionId() != created.GetSessionId() {
		t.Fatalf("expected session id %s, got %s", created.GetSessionId(), event.GetSessionId())
	}
	if len(event.GetParticipants()) != 1 {
		t.Fatalf("expected joined participant on the event, got %d", len(event.GetParticipants()))
	}
	participant := event.GetParticipants()[0]
	if participant.GetUserId() != "student-1" {
		t.Fatalf("expected user id student-1, got %s", participant.GetUserId())
	}
	if participant.GetDisplayName() != "Student Test" {
		t.Fatalf("expected display name Student Test, got %q", participant.GetDisplayName())
	}

	assertNoEmailField(t, event.ProtoReflect().Descriptor())
	assertNoEmailField(t, participant.ProtoReflect().Descriptor())
}
