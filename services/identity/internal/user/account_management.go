package user

import (
	"context"
	"strings"
)

type AccountManagementService struct {
	repository Repository
}

func NewAccountManagementService(repository Repository) *AccountManagementService {
	return &AccountManagementService{
		repository: repository,
	}
}

func (s *AccountManagementService) SetActive(
	ctx context.Context,
	requesterID string,
	requesterRole string,
	targetUserID string,
	isActive bool,
) error {
	if requesterRole != "administrator" {
		return ErrPermissionDenied
	}

	if requesterID == targetUserID && !isActive {
		return ErrCannotDeactivateSelf
	}

	return s.repository.SetActive(ctx, targetUserID, isActive)
}

func (s *AccountManagementService) SetRole(
	ctx context.Context,
	requesterRole string,
	targetUserID string,
	role string,
) error {
	if requesterRole != "administrator" {
		return ErrPermissionDenied
	}

	role = strings.ToLower(strings.TrimSpace(role))
	switch role {
	case "student", "professor", "administrator":
		// Valid role.
	default:
		return ErrInvalidRole
	}

	return s.repository.UpdateRole(ctx, targetUserID, role)
}

func (s *AccountManagementService) GetUser(
	ctx context.Context,
	userID string,
) (User, error) {
	userID = strings.TrimSpace(userID)
	if userID == "" {
		return User{}, ErrUserNotFound
	}

	return s.repository.FindByID(ctx, userID)
}
