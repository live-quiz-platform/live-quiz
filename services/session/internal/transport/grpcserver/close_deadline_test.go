package grpcserver

import (
	"context"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	sessionv1 "github.com/live-quiz-platform/live-quiz/services/session/api/session/v1"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/reflect/protoreflect"
)

func TestClockClosesQuestionAtDeadline(t *testing.T) {
	client := startJoinClientWithClock(t)
	created := openStartedSession(t, client)
	pool := openTestPool(t)

	stream := watchUntilSnapshot(t, client, "prof-1", "professor", created.GetSessionId())
	setSessionDeadline(t, pool, created.GetSessionId(), time.Now().UTC().Add(-time.Second))

	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		ctx, cancel := context.WithTimeout(callerContext("prof-1", "professor"), time.Second)
		got, err := client.GetSession(ctx, &sessionv1.GetSessionRequest{SessionId: created.GetSessionId()})
		cancel()
		if err != nil {
			t.Fatalf("GetSession: %v", err)
		}
		if got.GetState() == sessionv1.SessionState_SESSION_STATE_QUESTION_CLOSED {
			event := recvQuestionClosed(t, stream)
			assertClosedEventHasNoAnswers(t, event)
			return
		}
		time.Sleep(50 * time.Millisecond)
	}
	t.Fatal("expected clock to close the question after the deadline")
}

func TestSubmitAnswerAfterDeadlineRefusedWhileQuestionStillOpen(t *testing.T) {
	client := startJoinClient(t, nil, nil)
	created := openStartedSession(t, client)
	pool := openTestPool(t)
	setSessionDeadline(t, pool, created.GetSessionId(), time.Now().UTC().Add(-time.Second))

	ownerCtx, ownerCancel := context.WithTimeout(callerContext("prof-1", "professor"), 5*time.Second)
	defer ownerCancel()
	got, err := client.GetSession(ownerCtx, &sessionv1.GetSessionRequest{SessionId: created.GetSessionId()})
	if err != nil {
		t.Fatalf("GetSession: %v", err)
	}
	if got.GetState() != sessionv1.SessionState_SESSION_STATE_QUESTION_OPEN {
		t.Fatalf("expected question still open before clock close, got %s", got.GetState())
	}

	studentCtx, studentCancel := context.WithTimeout(callerContext("student-1", "student"), 5*time.Second)
	defer studentCancel()
	_, err = client.SubmitAnswer(studentCtx, &sessionv1.SubmitAnswerRequest{
		SessionId: created.GetSessionId(),
		OptionIds: []string{"opt-any"},
	})
	if status.Code(err) != codes.FailedPrecondition {
		t.Fatalf("submit after deadline code = %v, want FailedPrecondition", status.Code(err))
	}

	got, err = client.GetSession(ownerCtx, &sessionv1.GetSessionRequest{SessionId: created.GetSessionId()})
	if err != nil {
		t.Fatalf("GetSession after submit: %v", err)
	}
	if got.GetState() != sessionv1.SessionState_SESSION_STATE_QUESTION_OPEN {
		t.Fatalf("submit refusal should not require the clock to have closed the question, got %s", got.GetState())
	}
}

func TestQuestionClosedHasNoCorrectFlagsOrChoices(t *testing.T) {
	client := startJoinClient(t, nil, nil)
	created := openStartedSession(t, client)
	stream := watchUntilSnapshot(t, client, "student-1", "student", created.GetSessionId())

	ownerCtx, ownerCancel := context.WithTimeout(callerContext("prof-1", "professor"), 5*time.Second)
	defer ownerCancel()
	if _, err := client.CloseQuestion(ownerCtx, &sessionv1.CloseQuestionRequest{SessionId: created.GetSessionId()}); err != nil {
		t.Fatalf("CloseQuestion: %v", err)
	}

	event := recvQuestionClosed(t, stream)
	if event.GetState() != sessionv1.SessionState_SESSION_STATE_QUESTION_CLOSED {
		t.Fatalf("expected question_closed state, got %s", event.GetState())
	}
	assertClosedEventHasNoAnswers(t, event)
	assertFieldsOnly(t, (&sessionv1.CloseQuestionRequest{}).ProtoReflect().Descriptor(), "session_id")
	assertFieldsOnly(t, (&sessionv1.SubmitAnswerRequest{}).ProtoReflect().Descriptor(), "session_id", "option_ids", "confidence")
}

func recvQuestionClosed(t *testing.T, stream sessionv1.SessionService_WatchSessionClient) *sessionv1.SessionEvent {
	t.Helper()
	for {
		event, err := stream.Recv()
		if err != nil {
			t.Fatalf("receive question_closed: %v", err)
		}
		if event.GetType() == sessionv1.SessionEventType_SESSION_EVENT_TYPE_QUESTION_CLOSED {
			return event
		}
	}
}

func assertClosedEventHasNoAnswers(t *testing.T, event *sessionv1.SessionEvent) {
	t.Helper()
	assertNoAnswerFields(t, event.ProtoReflect().Descriptor())
	if event.GetQuestion() != nil {
		assertPublicQuestionSchema(t, event.GetQuestion())
	}
}

func assertNoAnswerFields(t *testing.T, descriptor protoreflect.MessageDescriptor) {
	t.Helper()
	fields := descriptor.Fields()
	for i := 0; i < fields.Len(); i++ {
		field := fields.Get(i)
		name := string(field.Name())
		switch name {
		case "is_correct", "choices", "selected_option_ids", "answers", "option_ids":
			t.Fatalf("%s must not expose %s", descriptor.Name(), name)
		}
		if field.Kind() == protoreflect.MessageKind && field.Message() != nil && string(field.Message().FullName()) != "google.protobuf.Timestamp" {
			assertNoAnswerFields(t, field.Message())
		}
	}
}

func setSessionDeadline(t *testing.T, pool *pgxpool.Pool, sessionID string, deadline time.Time) {
	t.Helper()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	tag, err := pool.Exec(ctx, `UPDATE sessions SET deadline_at = $1 WHERE id = $2`, deadline, sessionID)
	if err != nil {
		t.Fatalf("set deadline: %v", err)
	}
	if tag.RowsAffected() != 1 {
		t.Fatalf("set deadline updated %d rows", tag.RowsAffected())
	}
}
