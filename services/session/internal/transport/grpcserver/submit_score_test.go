package grpcserver

import (
	"context"
	"testing"
	"time"

	sessionv1 "github.com/live-quiz-platform/live-quiz/services/session/api/session/v1"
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

func assertStoredScore(t *testing.T, sessionID, userID string, want float64) {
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
