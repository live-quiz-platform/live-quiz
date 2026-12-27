package session

import (
	"context"
	"sort"
)

const MaxLeaderboardEntries = 10

type LeaderboardEntry struct {
	Rank                   int
	UserID                 string
	DisplayName            string
	Score                  float64
	CumulativeAnswerTimeMs int64
}

type Leaderboard struct {
	Top             []LeaderboardEntry
	CurrentPosition int
	CurrentUser     *LeaderboardEntry
}

func BuildLeaderboard(entries []LeaderboardEntry, currentUserID string) Leaderboard {
	sorted := append([]LeaderboardEntry(nil), entries...)
	sort.Slice(sorted, func(i, j int) bool {
		if sorted[i].Score != sorted[j].Score {
			return sorted[i].Score > sorted[j].Score
		}
		if sorted[i].CumulativeAnswerTimeMs != sorted[j].CumulativeAnswerTimeMs {
			return sorted[i].CumulativeAnswerTimeMs < sorted[j].CumulativeAnswerTimeMs
		}
		return sorted[i].UserID < sorted[j].UserID
	})

	leaderboard := Leaderboard{}
	currentPosition := 0
	var currentUser *LeaderboardEntry
	for i := range sorted {
		sorted[i].Rank = i + 1
		if sorted[i].UserID == currentUserID {
			currentPosition = sorted[i].Rank
			copyEntry := sorted[i]
			currentUser = &copyEntry
		}
	}

	limit := len(sorted)
	if limit > MaxLeaderboardEntries {
		limit = MaxLeaderboardEntries
	}
	leaderboard.Top = append([]LeaderboardEntry(nil), sorted[:limit]...)
	leaderboard.CurrentPosition = currentPosition
	leaderboard.CurrentUser = currentUser
	return leaderboard
}

func GetLeaderboard(ctx context.Context, store SessionStore, userID, sessionID string) (Leaderboard, error) {
	if userID == "" {
		return Leaderboard{}, ErrPermissionDenied
	}

	item, err := store.GetByID(ctx, sessionID)
	if err != nil {
		return Leaderboard{}, err
	}
	if item.OwnerID != userID {
		joined, err := store.HasParticipant(ctx, sessionID, userID)
		if err != nil {
			return Leaderboard{}, err
		}
		if !joined {
			return Leaderboard{}, ErrPermissionDenied
		}
	}

	entries, err := store.ListLeaderboard(ctx, sessionID)
	if err != nil {
		return Leaderboard{}, err
	}
	return BuildLeaderboard(entries, userID), nil
}
