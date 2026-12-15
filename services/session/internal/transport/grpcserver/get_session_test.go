package grpcserver

import (
	"context"
	"testing"
	"time"

	sessionv1 "github.com/live-quiz-platform/live-quiz/services/session/api/session/v1"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestOwnerGetSessionReturnsLobbyCodeAndEmptyParticipants(t *testing.T) {
	client := startSessionClient(t, professorUser(), sampleQuiz())

	ctx, cancel := context.WithTimeout(callerContext("prof-1", "professor"), 5*time.Second)
	defer cancel()

	created, err := client.CreateSession(ctx, &sessionv1.CreateSessionRequest{QuizId: "quiz-1"})
	if err != nil {
		t.Fatalf("CreateSession: %v", err)
	}

	got, err := client.GetSession(ctx, &sessionv1.GetSessionRequest{SessionId: created.GetSessionId()})
	if err != nil {
		t.Fatalf("GetSession: %v", err)
	}

	if got.GetSessionId() != created.GetSessionId() {
		t.Errorf("expected session id %s, got %s", created.GetSessionId(), got.GetSessionId())
	}
	if got.GetJoinCode() != created.GetJoinCode() {
		t.Errorf("expected join code %s, got %s", created.GetJoinCode(), got.GetJoinCode())
	}
	if got.GetState() != sessionv1.SessionState_SESSION_STATE_LOBBY {
		t.Errorf("expected lobby, got %s", got.GetState())
	}
	if len(got.GetParticipants()) != 0 {
		t.Errorf("expected empty participants at create, got %d", len(got.GetParticipants()))
	}
}

func TestGetSessionResponseHasNoIsCorrect(t *testing.T) {
	response := &sessionv1.GetSessionResponse{}
	fields := response.ProtoReflect().Descriptor().Fields()
	for i := 0; i < fields.Len(); i++ {
		name := string(fields.Get(i).Name())
		if name == "is_correct" {
			t.Fatal("GetSessionResponse must not expose is_correct")
		}
	}

	participant := &sessionv1.Participant{}
	participantFields := participant.ProtoReflect().Descriptor().Fields()
	for i := 0; i < participantFields.Len(); i++ {
		name := string(participantFields.Get(i).Name())
		if name == "is_correct" {
			t.Fatal("Participant must not expose is_correct")
		}
	}
}

func TestNonOwnerCannotGetSession(t *testing.T) {
	client := startSessionClient(t, professorUser(), sampleQuiz())

	ownerCtx, ownerCancel := context.WithTimeout(callerContext("prof-1", "professor"), 5*time.Second)
	defer ownerCancel()

	created, err := client.CreateSession(ownerCtx, &sessionv1.CreateSessionRequest{QuizId: "quiz-1"})
	if err != nil {
		t.Fatalf("CreateSession: %v", err)
	}

	otherCtx, otherCancel := context.WithTimeout(callerContext("prof-2", "professor"), 5*time.Second)
	defer otherCancel()

	_, err = client.GetSession(otherCtx, &sessionv1.GetSessionRequest{SessionId: created.GetSessionId()})
	if status.Code(err) != codes.PermissionDenied {
		t.Fatalf("non-owner GetSession code = %v, want PermissionDenied", status.Code(err))
	}
}
