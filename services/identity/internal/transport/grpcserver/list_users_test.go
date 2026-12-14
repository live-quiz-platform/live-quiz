package grpcserver

import (
	"context"
	"testing"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	identityv1 "github.com/live-quiz-platform/live-quiz/services/identity/api/identity/v1"
	"github.com/live-quiz-platform/live-quiz/services/identity/internal/user"
)

func TestListUsers_AdminListsProfessors(t *testing.T) {
	repository := &mockUserRepository{
		listedUsers: []user.User{
			{
				ID:          "prof-1",
				Email:       "prof@example.com",
				DisplayName: "Prof One",
				Role:        "professor",
				IsActive:    true,
			},
		},
	}
	server := newTestServer(repository)

	response, err := server.ListUsers(
		contextWithCaller("admin-1", "administrator"),
		&identityv1.ListUsersRequest{Role: "professor", Page: 1, PageSize: 20},
	)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if response.GetTotal() != 1 || len(response.GetUsers()) != 1 {
		t.Fatalf("expected one professor, got %+v", response)
	}
	if response.GetUsers()[0].GetUserId() != "prof-1" {
		t.Errorf("unexpected user: %+v", response.GetUsers()[0])
	}
}

func TestListUsers_RequiresAdministrator(t *testing.T) {
	server := newTestServer(&mockUserRepository{})

	_, err := server.ListUsers(
		contextWithCaller("student-1", "student"),
		&identityv1.ListUsersRequest{Role: "professor"},
	)
	if status.Code(err) != codes.PermissionDenied {
		t.Errorf("expected PermissionDenied, got %v", status.Code(err))
	}
}

func TestListUsers_MissingCaller(t *testing.T) {
	server := newTestServer(&mockUserRepository{})

	_, err := server.ListUsers(
		context.Background(),
		&identityv1.ListUsersRequest{Role: "professor"},
	)
	if status.Code(err) != codes.Unauthenticated {
		t.Errorf("expected Unauthenticated, got %v", status.Code(err))
	}
}
