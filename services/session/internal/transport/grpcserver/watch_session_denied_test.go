package grpcserver

import (
	"context"
	"testing"
	"time"

	sessionv1 "github.com/live-quiz-platform/live-quiz/services/session/api/session/v1"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestStrangerWatchSessionIsPermissionDenied(t *testing.T) {
	client := startSessionClient(t, professorUser(), sampleQuiz())

	ownerCtx, ownerCancel := context.WithTimeout(callerContext("prof-1", "professor"), 5*time.Second)
	defer ownerCancel()

	created, err := client.CreateSession(ownerCtx, &sessionv1.CreateSessionRequest{QuizId: "quiz-1"})
	if err != nil {
		t.Fatalf("CreateSession: %v", err)
	}

	strangerCtx, strangerCancel := context.WithTimeout(callerContext("prof-2", "professor"), 5*time.Second)
	defer strangerCancel()

	stream, err := client.WatchSession(strangerCtx, &sessionv1.WatchSessionRequest{SessionId: created.GetSessionId()})
	if err != nil {
		if status.Code(err) != codes.PermissionDenied {
			t.Fatalf("stranger WatchSession code = %v, want PermissionDenied", status.Code(err))
		}
		return
	}

	_, err = stream.Recv()
	if status.Code(err) != codes.PermissionDenied {
		t.Fatalf("stranger WatchSession code = %v, want PermissionDenied", status.Code(err))
	}
}
