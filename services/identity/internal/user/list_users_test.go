package user

import (
	"context"
	"errors"
	"testing"
)

func TestAccountManagementService_ListUsers(t *testing.T) {
	professors := []User{
		{
			ID:          "prof-1",
			Email:       "prof@example.com",
			DisplayName: "Prof One",
			Role:        "professor",
			IsActive:    true,
		},
	}

	t.Run("administrator lists professors", func(t *testing.T) {
		repository := &FakeRepository{listedUsers: professors}
		service := NewAccountManagementService(repository)

		users, total, err := service.ListUsers(
			context.Background(),
			"administrator",
			"professor",
			1,
			20,
		)
		if err != nil {
			t.Fatalf("expected no error, got %v", err)
		}
		if total != 1 || len(users) != 1 {
			t.Fatalf("expected one professor, got total=%d users=%d", total, len(users))
		}
		if users[0].ID != "prof-1" {
			t.Errorf("unexpected user: %+v", users[0])
		}
		if repository.listRole != "professor" {
			t.Errorf("expected role filter professor, got %s", repository.listRole)
		}
	})

	t.Run("non-administrator cannot list users", func(t *testing.T) {
		repository := &FakeRepository{listedUsers: professors}
		service := NewAccountManagementService(repository)

		_, _, err := service.ListUsers(
			context.Background(),
			"student",
			"professor",
			1,
			20,
		)
		if !errors.Is(err, ErrPermissionDenied) {
			t.Fatalf("expected ErrPermissionDenied, got %v", err)
		}
		if repository.listCalled {
			t.Error("repository.ListByRole should not be called")
		}
	})

	t.Run("invalid role is rejected", func(t *testing.T) {
		repository := &FakeRepository{}
		service := NewAccountManagementService(repository)

		_, _, err := service.ListUsers(
			context.Background(),
			"administrator",
			"teacher",
			1,
			20,
		)
		if !errors.Is(err, ErrInvalidRole) {
			t.Fatalf("expected ErrInvalidRole, got %v", err)
		}
	})
}
