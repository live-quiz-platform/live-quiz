package grpcserver

import (
	"context"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	sessionv1 "github.com/live-quiz-platform/live-quiz/services/session/api/session/v1"
)

func TestSetPresenceDisconnectReconnectAndAnswerProgress(t *testing.T) {
	client := startJoinClient(t, nil, nil)
	created := openStartedSession(t, client)
	pool := openTestPool(t)

	optionID := currentOptionIDs(t, client, created.GetSessionId())[0]
	submitAs(t, client, created.GetSessionId(), "student-1", optionID)

	profStream := watchUntilSnapshot(t, client, "prof-1", "professor", created.GetSessionId())

	setPresenceAs(t, client, "student-1", created.GetSessionId(), false)

	progress := recvAnswerProgress(t, profStream)
	if progress.GetAnsweredCount() != 1 {
		t.Fatalf("answered_count after disconnect = %d, want 1", progress.GetAnsweredCount())
	}
	if progress.GetConnectedCount() != 0 {
		t.Fatalf("connected_count after disconnect = %d, want 0", progress.GetConnectedCount())
	}

	assertParticipantConnectedInDB(t, pool, created.GetSessionId(), "student-1", false)
	assertParticipantRowCount(t, pool, created.GetSessionId(), "student-1", 1)

	prof := getSessionAs(t, client, "prof-1", "professor", created.GetSessionId())
	if len(prof.GetParticipants()) != 1 {
		t.Fatalf("professor participant list len = %d, want 1", len(prof.GetParticipants()))
	}
	if prof.GetParticipants()[0].GetConnected() {
		t.Fatal("professor GetSession must show connected=false after disconnect")
	}

	setPresenceAs(t, client, "student-1", created.GetSessionId(), true)

	reconnected := recvAnswerProgress(t, profStream)
	if reconnected.GetAnsweredCount() != 1 {
		t.Fatalf("answered_count after reconnect = %d, want 1", reconnected.GetAnsweredCount())
	}
	if reconnected.GetConnectedCount() != 1 {
		t.Fatalf("connected_count after reconnect = %d, want 1", reconnected.GetConnectedCount())
	}

	assertParticipantConnectedInDB(t, pool, created.GetSessionId(), "student-1", true)
	assertParticipantRowCount(t, pool, created.GetSessionId(), "student-1", 1)

	prof = getSessionAs(t, client, "prof-1", "professor", created.GetSessionId())
	if len(prof.GetParticipants()) != 1 {
		t.Fatalf("after reconnect participant list len = %d, want 1", len(prof.GetParticipants()))
	}
	if !prof.GetParticipants()[0].GetConnected() {
		t.Fatal("professor GetSession must show connected=true after reconnect")
	}
}

func setPresenceAs(
	t *testing.T,
	client sessionv1.SessionServiceClient,
	userID string,
	sessionID string,
	connected bool,
) {
	t.Helper()
	ctx, cancel := context.WithTimeout(callerContext(userID, "student"), 5*time.Second)
	defer cancel()
	_, err := client.SetPresence(ctx, &sessionv1.SetPresenceRequest{
		SessionId: sessionID,
		Connected: connected,
	})
	if err != nil {
		t.Fatalf("SetPresence connected=%v: %v", connected, err)
	}
}

func assertParticipantConnectedInDB(t *testing.T, pool *pgxpool.Pool, sessionID, userID string, want bool) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var connected bool
	err := pool.QueryRow(
		ctx,
		`SELECT connected FROM session_participants WHERE session_id = $1 AND user_id = $2`,
		sessionID,
		userID,
	).Scan(&connected)
	if err != nil {
		t.Fatalf("load connected: %v", err)
	}
	if connected != want {
		t.Fatalf("connected = %v, want %v", connected, want)
	}
}

func assertParticipantRowCount(t *testing.T, pool *pgxpool.Pool, sessionID, userID string, want int) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var count int
	err := pool.QueryRow(
		ctx,
		`SELECT COUNT(*) FROM session_participants WHERE session_id = $1 AND user_id = $2`,
		sessionID,
		userID,
	).Scan(&count)
	if err != nil {
		t.Fatalf("count participants: %v", err)
	}
	if count != want {
		t.Fatalf("participant rows = %d, want %d", count, want)
	}
}
