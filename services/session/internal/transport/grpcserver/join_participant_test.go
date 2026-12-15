package grpcserver

import (
	"context"
	"testing"
	"time"

	sessionv1 "github.com/live-quiz-platform/live-quiz/services/session/api/session/v1"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/reflect/protoreflect"
)

func TestJoinSessionStoresDisplayNameAndConnected(t *testing.T) {
	client := startJoinClient(t, nil, nil)
	created := createLobbySession(t, client)
	pool := openTestPool(t)

	ctx, cancel := context.WithTimeout(callerContext("student-1", "student"), 5*time.Second)
	defer cancel()

	joined, err := client.JoinSession(ctx, &sessionv1.JoinSessionRequest{Code: created.GetJoinCode()})
	if err != nil {
		t.Fatalf("JoinSession: %v", err)
	}
	if joined.GetSessionId() != created.GetSessionId() {
		t.Fatalf("expected session id %s, got %s", created.GetSessionId(), joined.GetSessionId())
	}
	if joined.GetState() != sessionv1.SessionState_SESSION_STATE_LOBBY {
		t.Fatalf("expected lobby, got %s", joined.GetState())
	}

	var displayName string
	var connected bool
	err = pool.QueryRow(
		ctx,
		`SELECT display_name, connected
		 FROM session_participants
		 WHERE session_id = $1 AND user_id = $2`,
		created.GetSessionId(),
		"student-1",
	).Scan(&displayName, &connected)
	if err != nil {
		t.Fatalf("load participant: %v", err)
	}
	if displayName != "Student Test" {
		t.Fatalf("stored display_name = %q, want Student Test", displayName)
	}
	if !connected {
		t.Fatal("new participant must be connected")
	}

	var emailColumn *string
	if err := pool.QueryRow(
		ctx,
		`SELECT column_name
		 FROM information_schema.columns
		 WHERE table_schema = 'public'
		   AND table_name = 'session_participants'
		   AND column_name = 'email'`,
	).Scan(&emailColumn); err == nil {
		t.Fatal("session_participants must not store email")
	}
}

func TestSecondJoinSameStudentIsFailedPrecondition(t *testing.T) {
	client := startJoinClient(t, nil, nil)
	created := createLobbySession(t, client)
	pool := openTestPool(t)

	ctx, cancel := context.WithTimeout(callerContext("student-1", "student"), 5*time.Second)
	defer cancel()

	if _, err := client.JoinSession(ctx, &sessionv1.JoinSessionRequest{Code: created.GetJoinCode()}); err != nil {
		t.Fatalf("first JoinSession: %v", err)
	}

	_, err := client.JoinSession(ctx, &sessionv1.JoinSessionRequest{Code: created.GetJoinCode()})
	if status.Code(err) != codes.FailedPrecondition {
		t.Fatalf("second JoinSession code = %v, want FailedPrecondition", status.Code(err))
	}

	var count int
	if err := pool.QueryRow(
		ctx,
		`SELECT COUNT(*) FROM session_participants WHERE session_id = $1 AND user_id = $2`,
		created.GetSessionId(),
		"student-1",
	).Scan(&count); err != nil {
		t.Fatalf("count participant rows: %v", err)
	}
	if count != 1 {
		t.Fatalf("expected one participant row after duplicate join, got %d", count)
	}
}

func TestGetSessionListsJoinedDisplayNameOnce(t *testing.T) {
	client := startJoinClient(t, nil, nil)
	created := createLobbySession(t, client)

	studentCtx, studentCancel := context.WithTimeout(callerContext("student-1", "student"), 5*time.Second)
	defer studentCancel()
	if _, err := client.JoinSession(studentCtx, &sessionv1.JoinSessionRequest{Code: created.GetJoinCode()}); err != nil {
		t.Fatalf("JoinSession: %v", err)
	}

	ownerCtx, ownerCancel := context.WithTimeout(callerContext("prof-1", "professor"), 5*time.Second)
	defer ownerCancel()
	got, err := client.GetSession(ownerCtx, &sessionv1.GetSessionRequest{SessionId: created.GetSessionId()})
	if err != nil {
		t.Fatalf("GetSession: %v", err)
	}
	if len(got.GetParticipants()) != 1 {
		t.Fatalf("expected one participant, got %d", len(got.GetParticipants()))
	}
	participant := got.GetParticipants()[0]
	if participant.GetUserId() != "student-1" {
		t.Fatalf("expected user id student-1, got %s", participant.GetUserId())
	}
	if participant.GetDisplayName() != "Student Test" {
		t.Fatalf("expected display name Student Test, got %q", participant.GetDisplayName())
	}

	assertNoEmailField(t, (&sessionv1.Participant{}).ProtoReflect().Descriptor())
	assertNoEmailField(t, got.ProtoReflect().Descriptor())
}

func assertNoEmailField(t *testing.T, descriptor protoreflect.MessageDescriptor) {
	t.Helper()
	fields := descriptor.Fields()
	for i := 0; i < fields.Len(); i++ {
		if string(fields.Get(i).Name()) == "email" {
			t.Fatalf("%s must not expose email", descriptor.Name())
		}
	}
}
