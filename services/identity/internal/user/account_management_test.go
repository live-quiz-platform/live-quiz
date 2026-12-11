package user

import (
	"context"
	"errors"
	"testing"
)

func TestAccountManagementService_SetActive(t *testing.T) {
	tests := []struct {
		name          string
		requesterID   string
		requesterRole string
		targetUserID  string
		isActive      bool
		repositoryErr error
		wantErr       error
		wantCall      bool
	}{
		{
			name:          "administrator activates account",
			requesterID:   "admin-1",
			requesterRole: "administrator",
			targetUserID:  "user-1",
			isActive:      true,
			wantCall:      true,
		},
		{
			name:          "administrator deactivates another account",
			requesterID:   "admin-1",
			requesterRole: "administrator",
			targetUserID:  "user-1",
			isActive:      false,
			wantCall:      true,
		},
		{
			name:          "non-administrator cannot change account status",
			requesterID:   "user-1",
			requesterRole: "student",
			targetUserID:  "user-2",
			isActive:      false,
			wantErr:       ErrPermissionDenied,
		},
		{
			name:          "administrator cannot deactivate own account",
			requesterID:   "admin-1",
			requesterRole: "administrator",
			targetUserID:  "admin-1",
			isActive:      false,
			wantErr:       ErrCannotDeactivateSelf,
		},
		{
			name:          "administrator can activate own account",
			requesterID:   "admin-1",
			requesterRole: "administrator",
			targetUserID:  "admin-1",
			isActive:      true,
			wantCall:      true,
		},
		{
			name:          "repository error is returned",
			requesterID:   "admin-1",
			requesterRole: "administrator",
			targetUserID:  "user-1",
			isActive:      false,
			repositoryErr: ErrUserNotFound,
			wantErr:       ErrUserNotFound,
			wantCall:      true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repository := &FakeRepository{
				setActiveErr: tt.repositoryErr,
			}

			service := NewAccountManagementService(repository)

			err := service.SetActive(
				context.Background(),
				tt.requesterID,
				tt.requesterRole,
				tt.targetUserID,
				tt.isActive,
			)

			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("expected error %v, got %v", tt.wantErr, err)
			}

			if repository.setActiveCalled != tt.wantCall {
				t.Fatalf(
					"expected repository call %v, got %v",
					tt.wantCall,
					repository.setActiveCalled,
				)
			}

			if tt.wantCall {
				if repository.setActiveUserID != tt.targetUserID {
					t.Errorf("unexpected target user ID: %s", repository.setActiveUserID)
				}

				if repository.setActiveValue != tt.isActive {
					t.Errorf("unexpected active value: %v", repository.setActiveValue)
				}
			}
		})
	}
}

func TestAccountManagementService_SetRole(t *testing.T) {
	tests := []struct {
		name          string
		requesterRole string
		targetUserID  string
		role          string
		repositoryErr error
		wantErr       error
		wantCall      bool
		wantRole      string
	}{
		{
			name:          "administrator changes user role",
			requesterRole: "administrator",
			targetUserID:  "user-1",
			role:          "professor",
			wantCall:      true,
			wantRole:      "professor",
		},
		{
			name:          "role is normalized",
			requesterRole: "administrator",
			targetUserID:  "user-1",
			role:          "  PROFESSOR  ",
			wantCall:      true,
			wantRole:      "professor",
		},
		{
			name:          "non-administrator cannot change roles",
			requesterRole: "student",
			targetUserID:  "user-1",
			role:          "professor",
			wantErr:       ErrPermissionDenied,
		},
		{
			name:          "empty role is rejected",
			requesterRole: "administrator",
			targetUserID:  "user-1",
			role:          "   ",
			wantErr:       ErrInvalidRole,
		},
		{
			name:          "repository error is returned",
			requesterRole: "administrator",
			targetUserID:  "user-1",
			role:          "professor",
			repositoryErr: ErrUserNotFound,
			wantErr:       ErrUserNotFound,
			wantCall:      true,
			wantRole:      "professor",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repository := &FakeRepository{
				updateRoleErr: tt.repositoryErr,
			}

			service := NewAccountManagementService(repository)

			err := service.SetRole(
				context.Background(),
				tt.requesterRole,
				tt.targetUserID,
				tt.role,
			)

			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("expected error %v, got %v", tt.wantErr, err)
			}

			if repository.updateRoleCalled != tt.wantCall {
				t.Fatalf(
					"expected repository call %v, got %v",
					tt.wantCall,
					repository.updateRoleCalled,
				)
			}

			if tt.wantCall {
				if repository.updatedUserID != tt.targetUserID {
					t.Errorf("unexpected target user ID: %s", repository.updatedUserID)
				}

				if repository.updatedRole != tt.wantRole {
					t.Errorf("expected role %s, got %s", tt.wantRole, repository.updatedRole)
				}
			}
		})
	}
}

func TestSetRole_InvalidRole(t *testing.T) {
	repository := &FakeRepository{}
	service := NewAccountManagementService(repository)

	err := service.SetRole(
		context.Background(),
		"administrator",
		"user-id",
		"superuser",
	)

	if !errors.Is(err, ErrInvalidRole) {
		t.Errorf("expected ErrInvalidRole, got %v", err)
	}

	if repository.updateRoleCalled {
		t.Error("repository.UpdateRole should not be called")
	}
}

func TestAccountManagementService_GetUser(t *testing.T) {
	expected := User{
		ID:          "user-123",
		Email:       "prof@example.com",
		DisplayName: "Prof One",
		Role:        "professor",
		IsActive:    true,
	}

	repository := &FakeRepository{foundUser: expected}
	service := NewAccountManagementService(repository)

	got, err := service.GetUser(context.Background(), "  user-123  ")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if got.ID != expected.ID || got.Role != expected.Role {
		t.Errorf("unexpected user returned: %+v", got)
	}

	if _, err := service.GetUser(context.Background(), "   "); !errors.Is(err, ErrUserNotFound) {
		t.Errorf("expected ErrUserNotFound for empty user ID, got %v", err)
	}
}
