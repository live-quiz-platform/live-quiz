package session

import (
	"testing"
)

func TestBuildLeaderboardSortsByScoreThenAnswerTime(t *testing.T) {
	entries := []LeaderboardEntry{
		{UserID: "slow", DisplayName: "Slow", Score: 1.0, CumulativeAnswerTimeMs: 3000},
		{UserID: "fast", DisplayName: "Fast", Score: 1.0, CumulativeAnswerTimeMs: 1000},
		{UserID: "top", DisplayName: "Top", Score: 2.0, CumulativeAnswerTimeMs: 5000},
	}

	got := BuildLeaderboard(entries, "fast")

	if got.CurrentPosition != 2 {
		t.Fatalf("current position = %d, want 2", got.CurrentPosition)
	}
	if len(got.Top) != 3 {
		t.Fatalf("top length = %d, want 3", len(got.Top))
	}
	if got.Top[0].UserID != "top" || got.Top[1].UserID != "fast" || got.Top[2].UserID != "slow" {
		t.Fatalf("unexpected leaderboard order: %+v", got.Top)
	}
}

func TestBuildLeaderboardLimitsTopTenAndKeepsCurrentPosition(t *testing.T) {
	entries := make([]LeaderboardEntry, 12)
	for i := range entries {
		entries[i] = LeaderboardEntry{
			UserID:                 string(rune('a' + i)),
			DisplayName:            string(rune('A' + i)),
			Score:                  float64(12 - i),
			CumulativeAnswerTimeMs: int64(i * 100),
		}
	}

	got := BuildLeaderboard(entries, "l")

	if len(got.Top) != 10 {
		t.Fatalf("top length = %d, want 10", len(got.Top))
	}
	if got.CurrentPosition != 12 {
		t.Fatalf("current position = %d, want 12", got.CurrentPosition)
	}
	if got.CurrentUser == nil || got.CurrentUser.UserID != "l" {
		t.Fatalf("current user not included: %+v", got.CurrentUser)
	}
}
