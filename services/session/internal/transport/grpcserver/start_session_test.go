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

func TestStartSessionOpensFirstQuestionWithinCopiedWindow(t *testing.T) {
	client := startJoinClient(t, nil, nil)
	created := createLobbySession(t, client)
	joinStudent(t, client, created.GetJoinCode())
	pool := openTestPool(t)

	before := time.Now()
	ctx, cancel := context.WithTimeout(callerContext("prof-1", "professor"), 5*time.Second)
	defer cancel()

	started, err := client.StartSession(ctx, &sessionv1.StartSessionRequest{SessionId: created.GetSessionId()})
	after := time.Now()
	if err != nil {
		t.Fatalf("StartSession: %v", err)
	}
	if started.GetState() != sessionv1.SessionState_SESSION_STATE_QUESTION_OPEN {
		t.Fatalf("expected question_open, got %s", started.GetState())
	}
	if started.GetCurrentQuestionPosition() != 1 {
		t.Fatalf("expected question position 1, got %d", started.GetCurrentQuestionPosition())
	}

	var state string
	var position int
	var deadline time.Time
	if err := pool.QueryRow(
		ctx,
		`SELECT state, current_question_position, deadline_at
		 FROM sessions
		 WHERE id = $1`,
		created.GetSessionId(),
	).Scan(&state, &position, &deadline); err != nil {
		t.Fatalf("load started session: %v", err)
	}
	if state != "question_open" {
		t.Fatalf("stored state = %s, want question_open", state)
	}
	if position != 1 {
		t.Fatalf("stored current question position = %d, want 1", position)
	}

	window := 20 * time.Second
	earliest := before.Add(window).Add(-2 * time.Second)
	latest := after.Add(window).Add(2 * time.Second)
	if deadline.Before(earliest) || deadline.After(latest) {
		t.Fatalf("deadline %s is outside the copied %s window [%s, %s]", deadline.UTC(), window, earliest.UTC(), latest.UTC())
	}
}

func TestProfessorWatchSessionReceivesQuestionOpened(t *testing.T) {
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

	joinStudent(t, client, created.GetJoinCode())
	joined, err := stream.Recv()
	if err != nil {
		t.Fatalf("receive participant_joined: %v", err)
	}
	if joined.GetType() != sessionv1.SessionEventType_SESSION_EVENT_TYPE_PARTICIPANT_JOINED {
		t.Fatalf("expected participant_joined before start, got %s", joined.GetType())
	}

	if _, err := client.StartSession(ownerCtx, &sessionv1.StartSessionRequest{SessionId: created.GetSessionId()}); err != nil {
		t.Fatalf("StartSession: %v", err)
	}

	event, err := stream.Recv()
	if err != nil {
		t.Fatalf("receive question_opened: %v", err)
	}
	if event.GetType() != sessionv1.SessionEventType_SESSION_EVENT_TYPE_QUESTION_OPENED {
		t.Fatalf("expected question_opened, got %s", event.GetType())
	}
	if event.GetState() != sessionv1.SessionState_SESSION_STATE_QUESTION_OPEN {
		t.Fatalf("expected question_open, got %s", event.GetState())
	}
	if event.GetSessionId() != created.GetSessionId() {
		t.Fatalf("expected session id %s, got %s", created.GetSessionId(), event.GetSessionId())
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
