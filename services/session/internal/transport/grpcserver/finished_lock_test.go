package grpcserver

import (
	"context"
	"io"
	"testing"
	"time"

	identityv1 "github.com/live-quiz-platform/live-quiz/services/session/api/identity/v1"
	sessionv1 "github.com/live-quiz-platform/live-quiz/services/session/api/session/v1"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestCommandsAfterFinishAreFailedPrecondition(t *testing.T) {
	client := startJoinClient(t, nil, nil)
	created := openStartedSession(t, client)
	optionID := currentOptionIDs(t, client, created.GetSessionId())[0]
	finishOwnedSession(t, client, created.GetSessionId())

	studentCtx, studentCancel := context.WithTimeout(callerContext("student-1", "student"), 5*time.Second)
	defer studentCancel()
	_, err := client.SubmitAnswer(studentCtx, &sessionv1.SubmitAnswerRequest{
		SessionId: created.GetSessionId(),
		OptionIds: []string{optionID},
	})
	if status.Code(err) != codes.FailedPrecondition {
		t.Fatalf("SubmitAnswer after finish code = %v, want FailedPrecondition", status.Code(err))
	}

	_, err = client.JoinSession(studentCtx, &sessionv1.JoinSessionRequest{Code: created.GetJoinCode()})
	if status.Code(err) != codes.FailedPrecondition {
		t.Fatalf("JoinSession after finish code = %v, want FailedPrecondition", status.Code(err))
	}

	ownerCtx, ownerCancel := context.WithTimeout(callerContext("prof-1", "professor"), 5*time.Second)
	defer ownerCancel()
	_, err = client.StartSession(ownerCtx, &sessionv1.StartSessionRequest{SessionId: created.GetSessionId()})
	if status.Code(err) != codes.FailedPrecondition {
		t.Fatalf("StartSession after finish code = %v, want FailedPrecondition", status.Code(err))
	}
	_, err = client.CloseQuestion(ownerCtx, &sessionv1.CloseQuestionRequest{SessionId: created.GetSessionId()})
	if status.Code(err) != codes.FailedPrecondition {
		t.Fatalf("CloseQuestion after finish code = %v, want FailedPrecondition", status.Code(err))
	}
	_, err = client.NextQuestion(ownerCtx, &sessionv1.NextQuestionRequest{SessionId: created.GetSessionId()})
	if status.Code(err) != codes.FailedPrecondition {
		t.Fatalf("NextQuestion after finish code = %v, want FailedPrecondition", status.Code(err))
	}
}

func TestWatchFinishedSessionSendsRankingSnapshotThenEnds(t *testing.T) {
	client := startRankingClient(t, map[string]*identityv1.GetUserResponse{
		"prof-1":    professorUser(),
		"student-1": namedStudent("student-1", "Ada"),
		"student-2": namedStudent("student-2", "Bob"),
	})
	created := createLobbySession(t, client)
	joinNamedStudent(t, client, created.GetJoinCode(), "student-1")
	joinNamedStudent(t, client, created.GetJoinCode(), "student-2")
	startOwnedSession(t, client, created.GetSessionId())

	correctID, _ := optionIDsByCorrectness(t, created.GetSessionId())
	submitAs(t, client, created.GetSessionId(), "student-1", correctID)
	finishOwnedSession(t, client, created.GetSessionId())

	ctx, cancel := context.WithTimeout(callerContext("student-1", "student"), 5*time.Second)
	defer cancel()
	stream, err := client.WatchSession(ctx, &sessionv1.WatchSessionRequest{SessionId: created.GetSessionId()})
	if err != nil {
		t.Fatalf("WatchSession: %v", err)
	}

	snapshot, err := stream.Recv()
	if err != nil {
		t.Fatalf("receive finished snapshot: %v", err)
	}
	if snapshot.GetType() != sessionv1.SessionEventType_SESSION_EVENT_TYPE_SNAPSHOT {
		t.Fatalf("expected snapshot, got %s", snapshot.GetType())
	}
	if snapshot.GetState() != sessionv1.SessionState_SESSION_STATE_FINISHED {
		t.Fatalf("snapshot state = %s, want finished", snapshot.GetState())
	}
	assertRankingNamesAndScores(t, snapshot.GetRanking(), []rankingWant{
		{name: "Ada", score: 1},
		{name: "Bob", score: 0},
	})

	_, err = stream.Recv()
	if err != io.EOF {
		t.Fatalf("expected stream to end after finished snapshot, got %v", err)
	}
}
