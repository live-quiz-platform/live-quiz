package grpcserver

import (
	"context"
	"testing"
	"time"

	sessionv1 "github.com/live-quiz-platform/live-quiz/services/session/api/session/v1"
)

func TestGetLeaderboardReturnsTopTenAndCurrentPosition(t *testing.T) {
	client := startJoinClient(t, nil, nil)
	created := openStartedSession(t, client)

	pool := openTestPool(t)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	for i := 1; i <= 12; i++ {
		userID := fmtStudent(i)
		_, err := pool.Exec(ctx, `
			INSERT INTO session_participants (session_id, user_id, display_name, connected)
			VALUES ($1, $2, $3, TRUE)
			ON CONFLICT (session_id, user_id) DO NOTHING`,
			created.GetSessionId(), userID, "Student "+fmtStudent(i))
		if err != nil {
			t.Fatalf("insert participant %s: %v", userID, err)
		}

		score := float64(13 - i)
		answerTimeMs := int64(i * 100)
		_, err = pool.Exec(ctx, `
			INSERT INTO session_answers
				(session_id, question_position, user_id, option_ids, score, answer_time_ms)
			VALUES ($1, 1, $2, '{}'::text[], $3, $4)
			ON CONFLICT (session_id, question_position, user_id) DO NOTHING`,
			created.GetSessionId(), userID, score, answerTimeMs)
		if err != nil {
			t.Fatalf("insert answer %s: %v", userID, err)
		}
	}

	currentCtx, currentCancel := context.WithTimeout(callerContext("student-12", "student"), 5*time.Second)
	defer currentCancel()
	response, err := client.GetLeaderboard(currentCtx, &sessionv1.GetLeaderboardRequest{
		SessionId: created.GetSessionId(),
	})
	if err != nil {
		t.Fatalf("GetLeaderboard: %v", err)
	}

	if len(response.GetTop()) != 10 {
		t.Fatalf("top length = %d, want 10", len(response.GetTop()))
	}
	if response.GetTop()[0].GetUserId() != "student-1" {
		t.Fatalf("first place = %q, want student-1", response.GetTop()[0].GetUserId())
	}
	if response.GetCurrentPosition() != 12 {
		t.Fatalf("current position = %d, want 12", response.GetCurrentPosition())
	}
	if response.GetCurrentUser().GetUserId() != "student-12" {
		t.Fatalf("current user = %q, want student-12", response.GetCurrentUser().GetUserId())
	}
}

func fmtStudent(i int) string {
	if i < 10 {
		return "student-" + string(rune('0'+i))
	}
	if i == 10 {
		return "student-10"
	}
	if i == 11 {
		return "student-11"
	}
	return "student-12"
}
