package grpcserver

import (
	"context"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	sessionv1 "github.com/live-quiz-platform/live-quiz/services/session/api/session/v1"
	"google.golang.org/protobuf/reflect/protoreflect"
)

func TestStudentAndProfessorQuestionOpenedOmitIsCorrect(t *testing.T) {
	client := startJoinClient(t, nil, nil)
	created := createLobbySession(t, client)
	joinStudent(t, client, created.GetJoinCode())
	pool := openTestPool(t)

	professorStream := watchUntilSnapshot(t, client, "prof-1", "professor", created.GetSessionId())
	studentStream := watchUntilSnapshot(t, client, "student-1", "student", created.GetSessionId())

	ownerCtx, ownerCancel := context.WithTimeout(callerContext("prof-1", "professor"), 5*time.Second)
	defer ownerCancel()
	if _, err := client.StartSession(ownerCtx, &sessionv1.StartSessionRequest{SessionId: created.GetSessionId()}); err != nil {
		t.Fatalf("StartSession: %v", err)
	}

	professorEvent := recvQuestionOpened(t, professorStream, "professor")
	studentEvent := recvQuestionOpened(t, studentStream, "student")

	assertPublicQuestion(t, professorEvent.GetQuestion())
	assertPublicQuestion(t, studentEvent.GetQuestion())
	if professorEvent.GetQuestion().GetText() != studentEvent.GetQuestion().GetText() {
		t.Fatalf("professor text %q differs from student text %q", professorEvent.GetQuestion().GetText(), studentEvent.GetQuestion().GetText())
	}

	assertPublicQuestionSchema(t, professorEvent.GetQuestion())
	assertPublicQuestionSchema(t, studentEvent.GetQuestion())
	assertStoredCorrectOption(t, pool, created.GetSessionId())
}

func watchUntilSnapshot(
	t *testing.T,
	client sessionv1.SessionServiceClient,
	userID string,
	role string,
	sessionID string,
) sessionv1.SessionService_WatchSessionClient {
	t.Helper()

	ctx, cancel := context.WithTimeout(callerContext(userID, role), 8*time.Second)
	t.Cleanup(cancel)

	stream, err := client.WatchSession(ctx, &sessionv1.WatchSessionRequest{SessionId: sessionID})
	if err != nil {
		t.Fatalf("%s WatchSession: %v", role, err)
	}
	snapshot, err := stream.Recv()
	if err != nil {
		t.Fatalf("%s snapshot: %v", role, err)
	}
	if snapshot.GetType() != sessionv1.SessionEventType_SESSION_EVENT_TYPE_SNAPSHOT {
		t.Fatalf("%s expected snapshot, got %s", role, snapshot.GetType())
	}
	return stream
}

func recvQuestionOpened(
	t *testing.T,
	stream sessionv1.SessionService_WatchSessionClient,
	role string,
) *sessionv1.SessionEvent {
	t.Helper()

	for {
		event, err := stream.Recv()
		if err != nil {
			t.Fatalf("%s receive question_opened: %v", role, err)
		}
		if event.GetType() == sessionv1.SessionEventType_SESSION_EVENT_TYPE_QUESTION_OPENED {
			return event
		}
	}
}

func assertPublicQuestion(t *testing.T, question *sessionv1.LiveQuestion) {
	t.Helper()
	if question == nil {
		t.Fatal("expected public question on the live payload")
	}
	if question.GetPosition() != 1 {
		t.Fatalf("expected position 1, got %d", question.GetPosition())
	}
	if question.GetText() != "What is 2+2?" {
		t.Fatalf("expected question text, got %q", question.GetText())
	}
	if question.GetType() != "SINGLE_CHOICE" {
		t.Fatalf("expected SINGLE_CHOICE, got %q", question.GetType())
	}
	if question.GetDeadlineAt() == nil || question.GetDeadlineAt().AsTime().IsZero() {
		t.Fatal("expected deadline_at on the live question")
	}
	if len(question.GetOptions()) != 2 {
		t.Fatalf("expected 2 options, got %d", len(question.GetOptions()))
	}
	for _, option := range question.GetOptions() {
		if option.GetId() == "" || option.GetText() == "" {
			t.Fatalf("option must include id and text, got id=%q text=%q", option.GetId(), option.GetText())
		}
	}
}

func assertPublicQuestionSchema(t *testing.T, question *sessionv1.LiveQuestion) {
	t.Helper()
	assertFieldsOnly(t, question.ProtoReflect().Descriptor(), "position", "text", "type", "options", "deadline_at")
	if len(question.GetOptions()) == 0 {
		t.Fatal("expected options to inspect")
	}
	assertFieldsOnly(t, question.GetOptions()[0].ProtoReflect().Descriptor(), "id", "text")
}

func assertFieldsOnly(t *testing.T, descriptor protoreflect.MessageDescriptor, allowed ...string) {
	t.Helper()
	allowedFields := make(map[string]struct{}, len(allowed))
	for _, name := range allowed {
		allowedFields[name] = struct{}{}
	}
	fields := descriptor.Fields()
	for i := 0; i < fields.Len(); i++ {
		name := string(fields.Get(i).Name())
		if _, ok := allowedFields[name]; !ok {
			t.Fatalf("%s exposes unexpected field %s", descriptor.Name(), name)
		}
	}
}

func assertStoredCorrectOption(t *testing.T, pool *pgxpool.Pool, sessionID string) {
	t.Helper()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var correct int
	err := pool.QueryRow(
		ctx,
		`SELECT COUNT(*)
		 FROM session_options o
		 JOIN session_questions q ON q.id = o.session_question_id
		 WHERE q.session_id = $1 AND o.is_correct = TRUE`,
		sessionID,
	).Scan(&correct)
	if err != nil {
		t.Fatalf("count stored correct options: %v", err)
	}
	if correct != 1 {
		t.Fatalf("expected one stored correct option, got %d", correct)
	}
}
