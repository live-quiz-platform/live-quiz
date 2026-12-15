package grpcserver

import (
	"context"
	"testing"
	"time"

	sessionv1 "github.com/live-quiz-platform/live-quiz/services/session/api/session/v1"
	"github.com/live-quiz-platform/live-quiz/services/session/internal/session"
	"github.com/live-quiz-platform/live-quiz/services/session/internal/session/postgres"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/reflect/protoreflect"
)

func TestFinishSessionInLobbyRejected(t *testing.T) {
	client := startJoinClient(t, nil, nil)
	created := createLobbySession(t, client)

	ownerCtx, ownerCancel := context.WithTimeout(callerContext("prof-1", "professor"), 5*time.Second)
	defer ownerCancel()
	_, err := client.FinishSession(ownerCtx, &sessionv1.FinishSessionRequest{SessionId: created.GetSessionId()})
	if status.Code(err) != codes.FailedPrecondition {
		t.Fatalf("finish in lobby code = %v, want FailedPrecondition", status.Code(err))
	}

	got, err := client.GetSession(ownerCtx, &sessionv1.GetSessionRequest{SessionId: created.GetSessionId()})
	if err != nil {
		t.Fatalf("GetSession: %v", err)
	}
	if got.GetState() != sessionv1.SessionState_SESSION_STATE_LOBBY {
		t.Fatalf("lobby finish changed state to %s", got.GetState())
	}
}

func TestFinishSessionBeforeLastQuestionClosedRejected(t *testing.T) {
	client := startTwoQuestionClient(t)
	created := openStartedSession(t, client)

	ownerCtx, ownerCancel := context.WithTimeout(callerContext("prof-1", "professor"), 5*time.Second)
	defer ownerCancel()
	_, err := client.FinishSession(ownerCtx, &sessionv1.FinishSessionRequest{SessionId: created.GetSessionId()})
	if status.Code(err) != codes.FailedPrecondition {
		t.Fatalf("finish while question open code = %v, want FailedPrecondition", status.Code(err))
	}

	got, err := client.GetSession(ownerCtx, &sessionv1.GetSessionRequest{SessionId: created.GetSessionId()})
	if err != nil {
		t.Fatalf("GetSession: %v", err)
	}
	if got.GetState() != sessionv1.SessionState_SESSION_STATE_QUESTION_OPEN {
		t.Fatalf("open question finish changed state to %s", got.GetState())
	}

	if _, err := client.CloseQuestion(ownerCtx, &sessionv1.CloseQuestionRequest{SessionId: created.GetSessionId()}); err != nil {
		t.Fatalf("CloseQuestion: %v", err)
	}
	_, err = client.FinishSession(ownerCtx, &sessionv1.FinishSessionRequest{SessionId: created.GetSessionId()})
	if status.Code(err) != codes.FailedPrecondition {
		t.Fatalf("finish before last question code = %v, want FailedPrecondition", status.Code(err))
	}

	got, err = client.GetSession(ownerCtx, &sessionv1.GetSessionRequest{SessionId: created.GetSessionId()})
	if err != nil {
		t.Fatalf("GetSession after early finish: %v", err)
	}
	if got.GetState() != sessionv1.SessionState_SESSION_STATE_QUESTION_CLOSED {
		t.Fatalf("early finish changed state to %s", got.GetState())
	}
}

func TestFinishSessionSetsFinishedAndEmitsSessionFinished(t *testing.T) {
	client := startJoinClient(t, nil, nil)
	created := openStartedSession(t, client)
	stream := watchUntilSnapshot(t, client, "student-1", "student", created.GetSessionId())

	ownerCtx, ownerCancel := context.WithTimeout(callerContext("prof-1", "professor"), 5*time.Second)
	defer ownerCancel()
	if _, err := client.CloseQuestion(ownerCtx, &sessionv1.CloseQuestionRequest{SessionId: created.GetSessionId()}); err != nil {
		t.Fatalf("CloseQuestion: %v", err)
	}

	finished, err := client.FinishSession(ownerCtx, &sessionv1.FinishSessionRequest{SessionId: created.GetSessionId()})
	if err != nil {
		t.Fatalf("FinishSession: %v", err)
	}
	if finished.GetState() != sessionv1.SessionState_SESSION_STATE_FINISHED {
		t.Fatalf("FinishSession state = %s, want finished", finished.GetState())
	}

	got, err := client.GetSession(ownerCtx, &sessionv1.GetSessionRequest{SessionId: created.GetSessionId()})
	if err != nil {
		t.Fatalf("GetSession: %v", err)
	}
	if got.GetState() != sessionv1.SessionState_SESSION_STATE_FINISHED {
		t.Fatalf("persisted state = %s, want finished", got.GetState())
	}

	event := recvSessionFinished(t, stream)
	if event.GetState() != sessionv1.SessionState_SESSION_STATE_FINISHED {
		t.Fatalf("session_finished state = %s, want finished", event.GetState())
	}
	assertNoRankingPayload(t, event.ProtoReflect().Descriptor())
}

func TestFinishSessionReleasesJoinCodeForNewSession(t *testing.T) {
	client := startJoinClient(t, nil, nil)
	created := openStartedSession(t, client)

	ownerCtx, ownerCancel := context.WithTimeout(callerContext("prof-1", "professor"), 5*time.Second)
	defer ownerCancel()
	if _, err := client.CloseQuestion(ownerCtx, &sessionv1.CloseQuestionRequest{SessionId: created.GetSessionId()}); err != nil {
		t.Fatalf("CloseQuestion: %v", err)
	}
	if _, err := client.FinishSession(ownerCtx, &sessionv1.FinishSessionRequest{SessionId: created.GetSessionId()}); err != nil {
		t.Fatalf("FinishSession: %v", err)
	}

	repo := postgres.NewRepository(openTestPool(t))
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	held, err := repo.JoinCodeHeld(ctx, created.GetJoinCode())
	if err != nil {
		t.Fatalf("JoinCodeHeld: %v", err)
	}
	if held {
		t.Fatal("finished session still holds its join code")
	}

	reused, err := repo.Save(ctx, session.Session{
		OwnerID:                "prof-1",
		SourceQuizID:           "quiz-1",
		Title:                  "Reuse",
		JoinCode:               created.GetJoinCode(),
		State:                  session.StateLobby,
		TimePerQuestionSeconds: 20,
	})
	if err != nil {
		t.Fatalf("reuse join code after finish: %v", err)
	}
	if reused.JoinCode != created.GetJoinCode() {
		t.Fatalf("reused join code = %q, want %q", reused.JoinCode, created.GetJoinCode())
	}

	next, err := client.CreateSession(ownerCtx, &sessionv1.CreateSessionRequest{QuizId: "quiz-1"})
	if err != nil {
		t.Fatalf("CreateSession after finish: %v", err)
	}
	if next.GetState() != sessionv1.SessionState_SESSION_STATE_LOBBY {
		t.Fatalf("new session state = %s, want lobby", next.GetState())
	}
}

func recvSessionFinished(t *testing.T, stream sessionv1.SessionService_WatchSessionClient) *sessionv1.SessionEvent {
	t.Helper()
	for {
		event, err := stream.Recv()
		if err != nil {
			t.Fatalf("receive session_finished: %v", err)
		}
		if event.GetType() == sessionv1.SessionEventType_SESSION_EVENT_TYPE_SESSION_FINISHED {
			return event
		}
	}
}

func assertNoRankingPayload(t *testing.T, descriptor protoreflect.MessageDescriptor) {
	t.Helper()
	fields := descriptor.Fields()
	for i := 0; i < fields.Len(); i++ {
		switch string(fields.Get(i).Name()) {
		case "ranking", "rankings", "standings", "scores", "score":
			t.Fatalf("session_finished must not include ranking field %s", fields.Get(i).Name())
		}
	}
}
