package grpcserver

import (
	"context"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	identityv1 "github.com/live-quiz-platform/live-quiz/services/session/api/identity/v1"
	sessionv1 "github.com/live-quiz-platform/live-quiz/services/session/api/session/v1"
	"google.golang.org/protobuf/reflect/protoreflect"
)

func TestFinishedRankingUnansweredParticipantHasZero(t *testing.T) {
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

	stream := watchUntilSnapshot(t, client, "student-1", "student", created.GetSessionId())
	finishOwnedSession(t, client, created.GetSessionId())

	event := recvSessionFinished(t, stream)
	ranking := event.GetRanking()
	assertRankingNamesAndScores(t, ranking, []rankingWant{
		{name: "Ada", score: 1},
		{name: "Bob", score: 0},
	})
	assertRankingEntrySchema(t, ranking)
}

func TestFinishedRankingTieBreaksByEarlierAnswerThenName(t *testing.T) {
	client := startRankingClient(t, map[string]*identityv1.GetUserResponse{
		"prof-1":    professorUser(),
		"student-1": namedStudent("student-1", "Zed"),
		"student-2": namedStudent("student-2", "Amy"),
		"student-3": namedStudent("student-3", "Bea"),
	})
	created := createLobbySession(t, client)
	joinNamedStudent(t, client, created.GetJoinCode(), "student-1")
	joinNamedStudent(t, client, created.GetJoinCode(), "student-2")
	joinNamedStudent(t, client, created.GetJoinCode(), "student-3")
	startOwnedSession(t, client, created.GetSessionId())

	correctID, _ := optionIDsByCorrectness(t, created.GetSessionId())
	submitAs(t, client, created.GetSessionId(), "student-1", correctID)
	time.Sleep(20 * time.Millisecond)
	submitAs(t, client, created.GetSessionId(), "student-2", correctID)
	submitAs(t, client, created.GetSessionId(), "student-3", correctID)

	pool := openTestPool(t)
	setAnswerSubmittedAt(t, pool, created.GetSessionId(), "student-2", time.Now().UTC().Add(-2*time.Second))
	setAnswerSubmittedAt(t, pool, created.GetSessionId(), "student-3", time.Now().UTC().Add(-2*time.Second))

	stream := watchUntilSnapshot(t, client, "student-1", "student", created.GetSessionId())
	finishOwnedSession(t, client, created.GetSessionId())

	event := recvSessionFinished(t, stream)
	assertRankingNamesAndScores(t, event.GetRanking(), []rankingWant{
		{name: "Amy", score: 1},
		{name: "Bea", score: 1},
		{name: "Zed", score: 1},
	})
}

func TestFinishedRankingMatchesGetSessionAndExcludesOptions(t *testing.T) {
	client := startRankingClient(t, map[string]*identityv1.GetUserResponse{
		"prof-1":    professorUser(),
		"student-1": namedStudent("student-1", "Ada"),
		"student-2": namedStudent("student-2", "Bob"),
	})
	created := createLobbySession(t, client)
	joinNamedStudent(t, client, created.GetJoinCode(), "student-1")
	joinNamedStudent(t, client, created.GetJoinCode(), "student-2")
	startOwnedSession(t, client, created.GetSessionId())

	correctID, wrongID := optionIDsByCorrectness(t, created.GetSessionId())
	submitAs(t, client, created.GetSessionId(), "student-1", correctID)
	submitAs(t, client, created.GetSessionId(), "student-2", wrongID)

	stream := watchUntilSnapshot(t, client, "student-2", "student", created.GetSessionId())
	finishOwnedSession(t, client, created.GetSessionId())

	event := recvSessionFinished(t, stream)
	eventRanking := event.GetRanking()
	assertRankingEntrySchema(t, eventRanking)
	assertRankingNamesAndScores(t, eventRanking, []rankingWant{
		{name: "Ada", score: 1},
		{name: "Bob", score: 0},
	})

	ownerCtx, ownerCancel := context.WithTimeout(callerContext("prof-1", "professor"), 5*time.Second)
	defer ownerCancel()
	got, err := client.GetSession(ownerCtx, &sessionv1.GetSessionRequest{SessionId: created.GetSessionId()})
	if err != nil {
		t.Fatalf("GetSession: %v", err)
	}
	assertSameRanking(t, got.GetRanking(), eventRanking)
	assertRankingEntrySchema(t, got.GetRanking())
}

type rankingWant struct {
	name  string
	score float64
}

func startRankingClient(t *testing.T, users map[string]*identityv1.GetUserResponse) sessionv1.SessionServiceClient {
	t.Helper()
	client, _ := startSessionServerWithIdentity(t, &fakeIdentityServer{users: users}, sampleQuiz())
	return client
}

func namedStudent(userID, displayName string) *identityv1.GetUserResponse {
	user := studentUser(userID, true)
	user.DisplayName = displayName
	return user
}

func joinNamedStudent(t *testing.T, client sessionv1.SessionServiceClient, code, userID string) {
	t.Helper()
	ctx, cancel := context.WithTimeout(callerContext(userID, "student"), 5*time.Second)
	defer cancel()
	if _, err := client.JoinSession(ctx, &sessionv1.JoinSessionRequest{Code: code}); err != nil {
		t.Fatalf("JoinSession %s: %v", userID, err)
	}
}

func startOwnedSession(t *testing.T, client sessionv1.SessionServiceClient, sessionID string) {
	t.Helper()
	ctx, cancel := context.WithTimeout(callerContext("prof-1", "professor"), 5*time.Second)
	defer cancel()
	started, err := client.StartSession(ctx, &sessionv1.StartSessionRequest{SessionId: sessionID})
	if err != nil {
		t.Fatalf("StartSession: %v", err)
	}
	if started.GetState() != sessionv1.SessionState_SESSION_STATE_QUESTION_OPEN {
		t.Fatalf("expected question_open, got %s", started.GetState())
	}
}

func finishOwnedSession(t *testing.T, client sessionv1.SessionServiceClient, sessionID string) {
	t.Helper()
	ctx, cancel := context.WithTimeout(callerContext("prof-1", "professor"), 5*time.Second)
	defer cancel()
	if _, err := client.CloseQuestion(ctx, &sessionv1.CloseQuestionRequest{SessionId: sessionID}); err != nil {
		t.Fatalf("CloseQuestion: %v", err)
	}
	finished, err := client.FinishSession(ctx, &sessionv1.FinishSessionRequest{SessionId: sessionID})
	if err != nil {
		t.Fatalf("FinishSession: %v", err)
	}
	if finished.GetState() != sessionv1.SessionState_SESSION_STATE_FINISHED {
		t.Fatalf("expected finished, got %s", finished.GetState())
	}
}

func submitAs(t *testing.T, client sessionv1.SessionServiceClient, sessionID, userID, optionID string) {
	t.Helper()
	ctx, cancel := context.WithTimeout(callerContext(userID, "student"), 5*time.Second)
	defer cancel()
	got, err := client.SubmitAnswer(ctx, &sessionv1.SubmitAnswerRequest{
		SessionId: sessionID,
		OptionIds: []string{optionID},
	})
	if err != nil {
		t.Fatalf("SubmitAnswer %s: %v", userID, err)
	}
	if !got.GetAccepted() {
		t.Fatalf("expected accepted for %s", userID)
	}
}

func setAnswerSubmittedAt(t *testing.T, pool *pgxpool.Pool, sessionID, userID string, at time.Time) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	tag, err := pool.Exec(
		ctx,
		`UPDATE session_answers SET submitted_at = $1 WHERE session_id = $2 AND user_id = $3`,
		at,
		sessionID,
		userID,
	)
	if err != nil {
		t.Fatalf("set submitted_at for %s: %v", userID, err)
	}
	if tag.RowsAffected() != 1 {
		t.Fatalf("set submitted_at for %s updated %d rows", userID, tag.RowsAffected())
	}
}

func assertRankingNamesAndScores(t *testing.T, ranking []*sessionv1.RankingEntry, want []rankingWant) {
	t.Helper()
	if len(ranking) != len(want) {
		t.Fatalf("ranking len = %d, want %d (%v)", len(ranking), len(want), ranking)
	}
	for i := range want {
		if ranking[i].GetDisplayName() != want[i].name {
			t.Fatalf("ranking[%d].display_name = %q, want %q", i, ranking[i].GetDisplayName(), want[i].name)
		}
		if ranking[i].GetScore() != want[i].score {
			t.Fatalf("ranking[%d].score = %v, want %v", i, ranking[i].GetScore(), want[i].score)
		}
	}
}

func assertSameRanking(t *testing.T, got, want []*sessionv1.RankingEntry) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("GetSession ranking len = %d, want %d", len(got), len(want))
	}
	for i := range want {
		if got[i].GetDisplayName() != want[i].GetDisplayName() || got[i].GetScore() != want[i].GetScore() {
			t.Fatalf("GetSession ranking[%d] = {%s %v}, want {%s %v}",
				i, got[i].GetDisplayName(), got[i].GetScore(), want[i].GetDisplayName(), want[i].GetScore())
		}
	}
}

func assertRankingEntrySchema(t *testing.T, ranking []*sessionv1.RankingEntry) {
	t.Helper()
	if len(ranking) == 0 {
		t.Fatal("expected ranking entries to inspect")
	}
	assertFieldsOnly(t, ranking[0].ProtoReflect().Descriptor(), "display_name", "score")
	assertNoOptionIDsOnRanking(t, (&sessionv1.RankingEntry{}).ProtoReflect().Descriptor())
	assertNoOptionIDsOnRanking(t, (&sessionv1.SessionEvent{}).ProtoReflect().Descriptor())
	assertNoOptionIDsOnRanking(t, (&sessionv1.GetSessionResponse{}).ProtoReflect().Descriptor())
}

func assertNoOptionIDsOnRanking(t *testing.T, descriptor protoreflect.MessageDescriptor) {
	t.Helper()
	fields := descriptor.Fields()
	for i := 0; i < fields.Len(); i++ {
		switch string(fields.Get(i).Name()) {
		case "option_ids", "option_id", "options", "chosen_options":
			t.Fatalf("%s must not expose chosen options via %s", descriptor.Name(), fields.Get(i).Name())
		}
	}
}
