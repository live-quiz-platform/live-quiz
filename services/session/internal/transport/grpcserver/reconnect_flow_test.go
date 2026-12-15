package grpcserver

import (
	"context"
	"testing"
	"time"

	sessionv1 "github.com/live-quiz-platform/live-quiz/services/session/api/session/v1"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestReconnectMidQuestionPreservesAnswerState(t *testing.T) {
	client := startJoinClient(t, nil, nil)
	created := openStartedSession(t, client)
	pool := openTestPool(t)

	optionID := currentOptionIDs(t, client, created.GetSessionId())[0]
	submitAs(t, client, created.GetSessionId(), "student-1", optionID)
	scoreBefore := loadStoredScore(t, created.GetSessionId(), "student-1")

	setPresenceAs(t, client, "student-1", created.GetSessionId(), false)
	setPresenceAs(t, client, "student-1", created.GetSessionId(), true)

	assertParticipantRowCount(t, pool, created.GetSessionId(), "student-1", 1)

	got := getSessionAs(t, client, "student-1", "student", created.GetSessionId())
	if got.GetState() != sessionv1.SessionState_SESSION_STATE_QUESTION_OPEN {
		t.Fatalf("after reconnect state = %s, want question_open", got.GetState())
	}
	if got.GetRemainingMs() <= 0 {
		t.Fatalf("after reconnect remaining_ms = %d, want > 0", got.GetRemainingMs())
	}
	if !got.GetAlreadyAnswered() {
		t.Fatal("after reconnect already_answered must be true")
	}
	if len(got.GetOptionIds()) != 1 || got.GetOptionIds()[0] != optionID {
		t.Fatalf("after reconnect option_ids = %v, want [%s]", got.GetOptionIds(), optionID)
	}

	prof := getSessionAs(t, client, "prof-1", "professor", created.GetSessionId())
	if len(prof.GetParticipants()) != 1 {
		t.Fatalf("participant list len = %d, want 1", len(prof.GetParticipants()))
	}
	if prof.GetParticipants()[0].GetUserId() != "student-1" {
		t.Fatalf("participant user_id = %s, want student-1", prof.GetParticipants()[0].GetUserId())
	}
	if !prof.GetParticipants()[0].GetConnected() {
		t.Fatal("same participant must be connected after reconnect")
	}

	ctx, cancel := context.WithTimeout(callerContext("student-1", "student"), 5*time.Second)
	defer cancel()
	_, err := client.SubmitAnswer(ctx, &sessionv1.SubmitAnswerRequest{
		SessionId: created.GetSessionId(),
		OptionIds: []string{optionID},
	})
	if status.Code(err) != codes.FailedPrecondition {
		t.Fatalf("resubmit after reconnect code = %v, want FailedPrecondition", status.Code(err))
	}

	assertStoredScore(t, created.GetSessionId(), "student-1", scoreBefore)
	assertParticipantRowCount(t, pool, created.GetSessionId(), "student-1", 1)
}
