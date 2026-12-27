package grpcserver

import (
	"context"
	"testing"
	"time"

	identityv1 "github.com/live-quiz-platform/live-quiz/services/session/api/identity/v1"
	sessionv1 "github.com/live-quiz-platform/live-quiz/services/session/api/session/v1"
)

func TestParticipantGetSessionReconnectState(t *testing.T) {
	client := startRankingClient(t, map[string]*identityv1.GetUserResponse{
		"prof-1":    professorUser(),
		"student-1": namedStudent("student-1", "Ada"),
		"student-2": namedStudent("student-2", "Bob"),
	})
	created := createLobbySession(t, client)
	joinNamedStudent(t, client, created.GetJoinCode(), "student-1")
	joinNamedStudent(t, client, created.GetJoinCode(), "student-2")

	lobby := getSessionAs(t, client, "student-1", "student", created.GetSessionId())
	if lobby.GetState() != sessionv1.SessionState_SESSION_STATE_LOBBY {
		t.Fatalf("lobby state = %s, want lobby", lobby.GetState())
	}
	if lobby.GetQuestion() != nil {
		t.Fatal("lobby GetSession must not include a question")
	}
	if lobby.GetRemainingMs() != 0 {
		t.Fatalf("lobby remaining_ms = %d, want 0", lobby.GetRemainingMs())
	}
	if lobby.GetAlreadyAnswered() {
		t.Fatal("lobby already_answered must be false")
	}
	if len(lobby.GetOptionIds()) != 0 {
		t.Fatalf("lobby option_ids = %v, want empty", lobby.GetOptionIds())
	}

	startOwnedSession(t, client, created.GetSessionId())

	before := getSessionAs(t, client, "student-1", "student", created.GetSessionId())
	if before.GetState() != sessionv1.SessionState_SESSION_STATE_QUESTION_OPEN {
		t.Fatalf("mid-question state = %s, want question_open", before.GetState())
	}
	assertPublicQuestion(t, before.GetQuestion())
	assertPublicQuestionSchema(t, before.GetQuestion())
	if before.GetRemainingMs() <= 0 {
		t.Fatalf("remaining_ms = %d, want > 0", before.GetRemainingMs())
	}
	if before.GetAlreadyAnswered() {
		t.Fatal("already_answered must be false before submit")
	}
	if len(before.GetOptionIds()) != 0 {
		t.Fatalf("option_ids before submit = %v, want empty", before.GetOptionIds())
	}

	optionID := currentOptionIDs(t, client, created.GetSessionId())[0]
	submitAs(t, client, created.GetSessionId(), "student-1", optionID)
	scoreBefore := loadStoredScore(t, created.GetSessionId(), "student-1")

	after := getSessionAs(t, client, "student-1", "student", created.GetSessionId())
	if !after.GetAlreadyAnswered() {
		t.Fatal("already_answered must be true after submit")
	}
	if len(after.GetOptionIds()) != 1 || after.GetOptionIds()[0] != optionID {
		t.Fatalf("own option_ids = %v, want [%s]", after.GetOptionIds(), optionID)
	}
	assertPublicQuestion(t, after.GetQuestion())
	assertNoIsCorrectOnPayload(t, after)

	_ = getSessionAs(t, client, "student-1", "student", created.GetSessionId())
	assertStoredScore(t, created.GetSessionId(), "student-1", scoreBefore)

	other := getSessionAs(t, client, "student-2", "student", created.GetSessionId())
	if other.GetAlreadyAnswered() {
		t.Fatal("other student must not see already_answered for someone else")
	}
	if len(other.GetOptionIds()) != 0 {
		t.Fatalf("other student must not see option_ids, got %v", other.GetOptionIds())
	}

	prof := getSessionAs(t, client, "prof-1", "professor", created.GetSessionId())
	if len(prof.GetOptionIds()) != 0 {
		t.Fatalf("professor must not see individual option_ids, got %v", prof.GetOptionIds())
	}
	assertPublicQuestion(t, prof.GetQuestion())
	assertNoIsCorrectOnPayload(t, prof)
}

func getSessionAs(
	t *testing.T,
	client sessionv1.SessionServiceClient,
	userID string,
	role string,
	sessionID string,
) *sessionv1.GetSessionResponse {
	t.Helper()
	ctx, cancel := context.WithTimeout(callerContext(userID, role), 5*time.Second)
	defer cancel()
	got, err := client.GetSession(ctx, &sessionv1.GetSessionRequest{SessionId: sessionID})
	if err != nil {
		t.Fatalf("GetSession %s/%s: %v", role, userID, err)
	}
	return got
}

func assertNoIsCorrectOnPayload(t *testing.T, got *sessionv1.GetSessionResponse) {
	t.Helper()
	assertPublicQuestionSchema(t, got.GetQuestion())
	fields := got.ProtoReflect().Descriptor().Fields()
	for i := 0; i < fields.Len(); i++ {
		if string(fields.Get(i).Name()) == "is_correct" {
			t.Fatal("GetSessionResponse must not expose is_correct")
		}
	}
}
