package grpcserver

import (
	"context"
	"testing"
	"time"

	identityv1 "github.com/live-quiz-platform/live-quiz/services/session/api/identity/v1"
	sessionv1 "github.com/live-quiz-platform/live-quiz/services/session/api/session/v1"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestStudentCreateSessionIsPermissionDenied(t *testing.T) {
	client := startSessionClient(t, &identityv1.GetUserResponse{
		UserId:      "student-1",
		DisplayName: "Student Test",
		Role:        "student",
		IsActive:    true,
	}, sampleQuiz())

	ctx, cancel := context.WithTimeout(callerContext("student-1", "student"), 5*time.Second)
	defer cancel()

	_, err := client.CreateSession(ctx, &sessionv1.CreateSessionRequest{QuizId: "quiz-1"})
	if status.Code(err) != codes.PermissionDenied {
		t.Fatalf("student CreateSession code = %v, want PermissionDenied", status.Code(err))
	}
}

func TestInactiveProfessorCreateSessionIsRejected(t *testing.T) {
	client := startSessionClient(t, &identityv1.GetUserResponse{
		UserId:      "prof-1",
		DisplayName: "Prof Test",
		Role:        "professor",
		IsActive:    false,
	}, sampleQuiz())

	ctx, cancel := context.WithTimeout(callerContext("prof-1", "professor"), 5*time.Second)
	defer cancel()

	_, err := client.CreateSession(ctx, &sessionv1.CreateSessionRequest{QuizId: "quiz-1"})
	if status.Code(err) != codes.FailedPrecondition {
		t.Fatalf("inactive professor CreateSession code = %v, want FailedPrecondition", status.Code(err))
	}
}

func TestCreateSessionMissingRoleIsRejected(t *testing.T) {
	client := startSessionClient(t, professorUser(), sampleQuiz())

	ctx, cancel := context.WithTimeout(callerContext("prof-1", ""), 5*time.Second)
	defer cancel()

	_, err := client.CreateSession(ctx, &sessionv1.CreateSessionRequest{QuizId: "quiz-1"})
	if status.Code(err) != codes.PermissionDenied {
		t.Fatalf("missing role CreateSession code = %v, want PermissionDenied", status.Code(err))
	}
}

func TestCreateSessionMissingQuizIsNotFound(t *testing.T) {
	client := startSessionClient(t, professorUser(), sampleQuiz())

	ctx, cancel := context.WithTimeout(callerContext("prof-1", "professor"), 5*time.Second)
	defer cancel()

	_, err := client.CreateSession(ctx, &sessionv1.CreateSessionRequest{QuizId: "missing-quiz"})
	if status.Code(err) != codes.NotFound {
		t.Fatalf("missing quiz CreateSession code = %v, want NotFound", status.Code(err))
	}
}

func TestCreateSessionEmptyQuizIsFailedPrecondition(t *testing.T) {
	quiz := sampleQuiz()
	quiz.Questions = nil
	client := startSessionClient(t, professorUser(), quiz)

	ctx, cancel := context.WithTimeout(callerContext("prof-1", "professor"), 5*time.Second)
	defer cancel()

	_, err := client.CreateSession(ctx, &sessionv1.CreateSessionRequest{QuizId: "quiz-1"})
	if status.Code(err) != codes.FailedPrecondition {
		t.Fatalf("empty quiz CreateSession code = %v, want FailedPrecondition", status.Code(err))
	}
}
