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

func TestAcceptedAnswerIncrementsAnswerProgressForProfessorOnly(t *testing.T) {
	client := startJoinClient(t, nil, nil)
	created := openStartedSession(t, client)

	profStream := watchUntilSnapshot(t, client, "prof-1", "professor", created.GetSessionId())
	studentStream := watchUntilSnapshot(t, client, "student-1", "student", created.GetSessionId())

	optionID := currentOptionIDs(t, client, created.GetSessionId())[0]
	submitAs(t, client, created.GetSessionId(), "student-1", optionID)

	progress := recvAnswerProgress(t, profStream)
	if progress.GetAnsweredCount() != 1 {
		t.Fatalf("answered_count = %d, want 1", progress.GetAnsweredCount())
	}
	if progress.GetConnectedCount() != 1 {
		t.Fatalf("connected_count = %d, want 1", progress.GetConnectedCount())
	}
	assertAnswerProgressSchema(t, progress)

	assertNoAnswerProgressSoon(t, studentStream)
}

func TestRefusedAnswerLeavesAnswerProgressUnchanged(t *testing.T) {
	client := startJoinClient(t, nil, nil)
	created := openStartedSession(t, client)

	profStream := watchUntilSnapshot(t, client, "prof-1", "professor", created.GetSessionId())
	studentStream := watchUntilSnapshot(t, client, "student-1", "student", created.GetSessionId())

	optionID := currentOptionIDs(t, client, created.GetSessionId())[0]
	submitAs(t, client, created.GetSessionId(), "student-1", optionID)

	progress := recvAnswerProgress(t, profStream)
	if progress.GetAnsweredCount() != 1 {
		t.Fatalf("answered_count = %d, want 1 before refuse", progress.GetAnsweredCount())
	}

	ctx, cancel := context.WithTimeout(callerContext("student-1", "student"), 5*time.Second)
	defer cancel()
	_, err := client.SubmitAnswer(ctx, &sessionv1.SubmitAnswerRequest{
		SessionId: created.GetSessionId(),
		OptionIds: []string{optionID},
	})
	if status.Code(err) != codes.FailedPrecondition {
		t.Fatalf("duplicate SubmitAnswer code = %v, want FailedPrecondition", status.Code(err))
	}

	assertNoAnswerProgressSoon(t, profStream)
	assertNoAnswerProgressSoon(t, studentStream)
}

func recvAnswerProgress(t *testing.T, stream sessionv1.SessionService_WatchSessionClient) *sessionv1.AnswerProgress {
	t.Helper()
	deadline := time.After(3 * time.Second)
	for {
		type result struct {
			event *sessionv1.SessionEvent
			err   error
		}
		ch := make(chan result, 1)
		go func() {
			event, err := stream.Recv()
			ch <- result{event: event, err: err}
		}()
		select {
		case <-deadline:
			t.Fatal("timed out waiting for answer_progress")
		case got := <-ch:
			if got.err != nil {
				t.Fatalf("receive answer_progress: %v", got.err)
			}
			if got.event.GetType() == sessionv1.SessionEventType_SESSION_EVENT_TYPE_ANSWER_PROGRESS {
				if got.event.GetAnswerProgress() == nil {
					t.Fatal("answer_progress event missing payload")
				}
				if got.event.GetQuestion() != nil {
					t.Fatal("answer_progress must not carry question options")
				}
				return got.event.GetAnswerProgress()
			}
		}
	}
}

func assertNoAnswerProgressSoon(t *testing.T, stream sessionv1.SessionService_WatchSessionClient) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()

	type result struct {
		event *sessionv1.SessionEvent
		err   error
	}
	ch := make(chan result, 1)
	go func() {
		event, err := stream.Recv()
		ch <- result{event: event, err: err}
	}()

	select {
	case <-ctx.Done():
		return
	case got := <-ch:
		if got.err != nil {
			return
		}
		if got.event.GetType() == sessionv1.SessionEventType_SESSION_EVENT_TYPE_ANSWER_PROGRESS {
			t.Fatal("student stream must not receive answer_progress")
		}
	}
}

func assertAnswerProgressSchema(t *testing.T, progress *sessionv1.AnswerProgress) {
	t.Helper()
	assertFieldsOnly(t, progress.ProtoReflect().Descriptor(), "answered_count", "connected_count")
	assertNoAnswererIdentity(t, progress.ProtoReflect().Descriptor())
	assertNoAnswererIdentity(t, (&sessionv1.SessionEvent{}).ProtoReflect().Descriptor())
}

func assertNoAnswererIdentity(t *testing.T, descriptor protoreflect.MessageDescriptor) {
	t.Helper()
	fields := descriptor.Fields()
	for i := 0; i < fields.Len(); i++ {
		switch string(fields.Get(i).Name()) {
		case "user_id", "option_ids", "option_id", "answerer_id":
			t.Fatalf("%s must not expose %s", descriptor.Name(), fields.Get(i).Name())
		}
	}
}
