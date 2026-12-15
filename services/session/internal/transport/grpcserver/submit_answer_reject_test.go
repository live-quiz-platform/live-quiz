package grpcserver

import (
	"context"
	"testing"
	"time"

	identityv1 "github.com/live-quiz-platform/live-quiz/services/session/api/identity/v1"
	sessionv1 "github.com/live-quiz-platform/live-quiz/services/session/api/session/v1"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestSubmitAnswerNonParticipantIsRejectedAndSavesNothing(t *testing.T) {
	client := startJoinClient(t, map[string]*identityv1.GetUserResponse{
		"prof-1":    professorUser(),
		"student-1": studentUser("student-1", true),
		"student-2": studentUser("student-2", true),
	}, nil)
	created := openStartedSession(t, client)
	optionID := currentOptionIDs(t, client, created.GetSessionId())[0]

	ctx, cancel := context.WithTimeout(callerContext("student-2", "student"), 5*time.Second)
	defer cancel()
	_, err := client.SubmitAnswer(ctx, &sessionv1.SubmitAnswerRequest{
		SessionId: created.GetSessionId(),
		OptionIds: []string{optionID},
	})
	if err == nil {
		t.Fatal("expected non-participant submit to be rejected")
	}
	assertNoSavedAnswer(t, created.GetSessionId(), "student-2")
}

func TestSubmitAnswerClosedQuestionIsRejectedAndSavesNothing(t *testing.T) {
	client := startJoinClient(t, nil, nil)
	created := openStartedSession(t, client)
	optionID := currentOptionIDs(t, client, created.GetSessionId())[0]

	ownerCtx, ownerCancel := context.WithTimeout(callerContext("prof-1", "professor"), 5*time.Second)
	defer ownerCancel()
	if _, err := client.CloseQuestion(ownerCtx, &sessionv1.CloseQuestionRequest{SessionId: created.GetSessionId()}); err != nil {
		t.Fatalf("CloseQuestion: %v", err)
	}

	studentCtx, studentCancel := context.WithTimeout(callerContext("student-1", "student"), 5*time.Second)
	defer studentCancel()
	_, err := client.SubmitAnswer(studentCtx, &sessionv1.SubmitAnswerRequest{
		SessionId: created.GetSessionId(),
		OptionIds: []string{optionID},
	})
	if status.Code(err) != codes.FailedPrecondition {
		t.Fatalf("closed question submit code = %v, want FailedPrecondition", status.Code(err))
	}
	assertNoSavedAnswer(t, created.GetSessionId(), "student-1")
}

func TestSubmitAnswerPastDeadlineSavesNothing(t *testing.T) {
	client := startJoinClient(t, nil, nil)
	created := openStartedSession(t, client)
	optionID := currentOptionIDs(t, client, created.GetSessionId())[0]
	pool := openTestPool(t)
	setSessionDeadline(t, pool, created.GetSessionId(), time.Now().UTC().Add(-time.Second))

	studentCtx, studentCancel := context.WithTimeout(callerContext("student-1", "student"), 5*time.Second)
	defer studentCancel()
	_, err := client.SubmitAnswer(studentCtx, &sessionv1.SubmitAnswerRequest{
		SessionId: created.GetSessionId(),
		OptionIds: []string{optionID},
	})
	if status.Code(err) != codes.FailedPrecondition {
		t.Fatalf("past deadline submit code = %v, want FailedPrecondition", status.Code(err))
	}

	ownerCtx, ownerCancel := context.WithTimeout(callerContext("prof-1", "professor"), 5*time.Second)
	defer ownerCancel()
	got, err := client.GetSession(ownerCtx, &sessionv1.GetSessionRequest{SessionId: created.GetSessionId()})
	if err != nil {
		t.Fatalf("GetSession: %v", err)
	}
	if got.GetState() != sessionv1.SessionState_SESSION_STATE_QUESTION_OPEN {
		t.Fatalf("expected question still open, got %s", got.GetState())
	}
	assertNoSavedAnswer(t, created.GetSessionId(), "student-1")
}

func currentOptionIDs(t *testing.T, client sessionv1.SessionServiceClient, sessionID string) []string {
	t.Helper()

	ctx, cancel := context.WithTimeout(callerContext("student-1", "student"), 5*time.Second)
	defer cancel()

	stream, err := client.WatchSession(ctx, &sessionv1.WatchSessionRequest{SessionId: sessionID})
	if err != nil {
		t.Fatalf("WatchSession: %v", err)
	}
	snapshot, err := stream.Recv()
	if err != nil {
		t.Fatalf("receive snapshot: %v", err)
	}
	if snapshot.GetQuestion() == nil || len(snapshot.GetQuestion().GetOptions()) == 0 {
		t.Fatal("expected current question options on the snapshot")
	}

	ids := make([]string, 0, len(snapshot.GetQuestion().GetOptions()))
	for _, option := range snapshot.GetQuestion().GetOptions() {
		ids = append(ids, option.GetId())
	}
	return ids
}

func assertNoSavedAnswer(t *testing.T, sessionID, userID string) {
	t.Helper()

	pool := openTestPool(t)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var count int
	err := pool.QueryRow(
		ctx,
		`SELECT COUNT(*) FROM session_answers WHERE session_id = $1 AND user_id = $2`,
		sessionID,
		userID,
	).Scan(&count)
	if err != nil {
		t.Fatalf("count saved answers: %v", err)
	}
	if count != 0 {
		t.Fatalf("expected no saved answer, got %d", count)
	}
}
