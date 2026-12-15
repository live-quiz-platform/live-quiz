package grpcserver

import (
	"context"
	"testing"
	"time"

	sessionv1 "github.com/live-quiz-platform/live-quiz/services/session/api/session/v1"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestSubmitAnswerSingleCorrectStoresScoreOne(t *testing.T) {
	client := startJoinClient(t, nil, nil)
	created := openStartedSession(t, client)
	correctID, _ := optionIDsByCorrectness(t, created.GetSessionId())

	submitOne(t, client, created.GetSessionId(), correctID)
	assertStoredScore(t, created.GetSessionId(), "student-1", 1)
	assertSubmitReplyHasNoScore(t, client, created.GetSessionId())
}

func TestSubmitAnswerSingleWrongStoresScoreZero(t *testing.T) {
	client := startJoinClient(t, nil, nil)
	created := openStartedSession(t, client)
	_, wrongID := optionIDsByCorrectness(t, created.GetSessionId())

	submitOne(t, client, created.GetSessionId(), wrongID)
	assertStoredScore(t, created.GetSessionId(), "student-1", 0)
}

func TestSubmitAnswerMultiOneOfTwoCorrectStoresHalf(t *testing.T) {
	client := startQuizClient(t, multipleChoiceQuiz())
	created := openStartedSession(t, client)
	correctIDs, _ := optionIDGroups(t, created.GetSessionId())
	if len(correctIDs) != 2 {
		t.Fatalf("expected two correct options, got %d", len(correctIDs))
	}

	submitMany(t, client, created.GetSessionId(), correctIDs[:1])
	assertStoredScore(t, created.GetSessionId(), "student-1", 0.5)
	assertSubmitReplyHasNoScore(t, client, created.GetSessionId())
}

func TestSubmitAnswerMultiExtraWrongKeepsCorrectFraction(t *testing.T) {
	client := startQuizClient(t, multipleChoiceQuiz())
	created := openStartedSession(t, client)
	correctIDs, wrongIDs := optionIDGroups(t, created.GetSessionId())
	if len(correctIDs) < 1 || len(wrongIDs) < 1 {
		t.Fatal("expected correct and wrong options")
	}

	submitMany(t, client, created.GetSessionId(), []string{correctIDs[0], wrongIDs[0]})
	assertStoredScore(t, created.GetSessionId(), "student-1", 0.5)
}

func TestSubmitAnswerDuplicateKeepsFirstScore(t *testing.T) {
	client := startJoinClient(t, nil, nil)
	created := openStartedSession(t, client)
	correctID, wrongID := optionIDsByCorrectness(t, created.GetSessionId())

	submitOne(t, client, created.GetSessionId(), correctID)
	firstScore := loadStoredScore(t, created.GetSessionId(), "student-1")

	ctx, cancel := context.WithTimeout(callerContext("student-1", "student"), 5*time.Second)
	defer cancel()
	_, err := client.SubmitAnswer(ctx, &sessionv1.SubmitAnswerRequest{
		SessionId: created.GetSessionId(),
		OptionIds: []string{wrongID},
	})
	if status.Code(err) != codes.FailedPrecondition {
		t.Fatalf("duplicate submit code = %v, want FailedPrecondition", status.Code(err))
	}
	assertStoredScore(t, created.GetSessionId(), "student-1", firstScore)
	assertStoredScore(t, created.GetSessionId(), "student-1", 1)
	assertAnswerCount(t, created.GetSessionId(), "student-1", 1)
}

func submitMany(t *testing.T, client sessionv1.SessionServiceClient, sessionID string, optionIDs []string) {
	t.Helper()

	ctx, cancel := context.WithTimeout(callerContext("student-1", "student"), 5*time.Second)
	defer cancel()

	got, err := client.SubmitAnswer(ctx, &sessionv1.SubmitAnswerRequest{
		SessionId: sessionID,
		OptionIds: optionIDs,
	})
	if err != nil {
		t.Fatalf("SubmitAnswer: %v", err)
	}
	if !got.GetAccepted() {
		t.Fatal("expected accepted=true")
	}
	assertFieldsOnly(t, got.ProtoReflect().Descriptor(), "accepted")
	assertNoScoreFields(t, got.ProtoReflect().Descriptor())
}

func optionIDGroups(t *testing.T, sessionID string) ([]string, []string) {
	t.Helper()

	pool := openTestPool(t)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	rows, err := pool.Query(
		ctx,
		`SELECT o.id::text, o.is_correct
		 FROM session_options o
		 JOIN session_questions q ON q.id = o.session_question_id
		 WHERE q.session_id = $1 AND q.position = 1
		 ORDER BY o.position`,
		sessionID,
	)
	if err != nil {
		t.Fatalf("load option correctness: %v", err)
	}
	defer rows.Close()

	var correctIDs, wrongIDs []string
	for rows.Next() {
		var id string
		var correct bool
		if err := rows.Scan(&id, &correct); err != nil {
			t.Fatalf("scan option correctness: %v", err)
		}
		if correct {
			correctIDs = append(correctIDs, id)
		} else {
			wrongIDs = append(wrongIDs, id)
		}
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("iterate option correctness: %v", err)
	}
	return correctIDs, wrongIDs
}

func assertAnswerCount(t *testing.T, sessionID, userID string, want int) {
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
	if count != want {
		t.Fatalf("saved answer count = %d, want %d", count, want)
	}
}

func submitOne(t *testing.T, client sessionv1.SessionServiceClient, sessionID, optionID string) *sessionv1.SubmitAnswerResponse {
	t.Helper()

	ctx, cancel := context.WithTimeout(callerContext("student-1", "student"), 5*time.Second)
	defer cancel()

	got, err := client.SubmitAnswer(ctx, &sessionv1.SubmitAnswerRequest{
		SessionId: sessionID,
		OptionIds: []string{optionID},
	})
	if err != nil {
		t.Fatalf("SubmitAnswer: %v", err)
	}
	if !got.GetAccepted() {
		t.Fatal("expected accepted=true")
	}
	return got
}

func optionIDsByCorrectness(t *testing.T, sessionID string) (string, string) {
	t.Helper()

	pool := openTestPool(t)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	rows, err := pool.Query(
		ctx,
		`SELECT o.id::text, o.is_correct
		 FROM session_options o
		 JOIN session_questions q ON q.id = o.session_question_id
		 WHERE q.session_id = $1 AND q.position = 1
		 ORDER BY o.position`,
		sessionID,
	)
	if err != nil {
		t.Fatalf("load option correctness: %v", err)
	}
	defer rows.Close()

	var correctID, wrongID string
	for rows.Next() {
		var id string
		var correct bool
		if err := rows.Scan(&id, &correct); err != nil {
			t.Fatalf("scan option correctness: %v", err)
		}
		if correct {
			correctID = id
		} else {
			wrongID = id
		}
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("iterate option correctness: %v", err)
	}
	if correctID == "" || wrongID == "" {
		t.Fatal("expected one correct and one wrong option")
	}
	return correctID, wrongID
}

func loadStoredScore(t *testing.T, sessionID, userID string) float64 {
	t.Helper()

	pool := openTestPool(t)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var score float64
	err := pool.QueryRow(
		ctx,
		`SELECT score FROM session_answers WHERE session_id = $1 AND user_id = $2`,
		sessionID,
		userID,
	).Scan(&score)
	if err != nil {
		t.Fatalf("load stored score: %v", err)
	}
	return score
}

func assertStoredScore(t *testing.T, sessionID, userID string, want float64) {
	t.Helper()

	score := loadStoredScore(t, sessionID, userID)
	if score != want {
		t.Fatalf("stored score = %v, want %v", score, want)
	}
}

func assertSubmitReplyHasNoScore(t *testing.T, client sessionv1.SessionServiceClient, sessionID string) {
	t.Helper()
	_ = client
	_ = sessionID
	assertFieldsOnly(t, (&sessionv1.SubmitAnswerResponse{}).ProtoReflect().Descriptor(), "accepted")
}
