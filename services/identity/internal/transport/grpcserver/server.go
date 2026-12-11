package grpcserver

import (
	"context"
	"errors"
	"strings"

	identityv1 "github.com/live-quiz-platform/live-quiz/services/identity/api/identity/v1"
	"github.com/live-quiz-platform/live-quiz/services/identity/internal/token"
	"github.com/live-quiz-platform/live-quiz/services/identity/internal/user"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

type Server struct {
	identityv1.UnimplementedIdentityServiceServer

	registrationService      *user.RegistrationService
	authenticationService    *user.AuthenticationService
	tokenManager             *token.Manager
	refreshTokenService      *user.RefreshTokenService
	accountManagementService *user.AccountManagementService
}

func NewServer(
	registrationService *user.RegistrationService,
	authenticationService *user.AuthenticationService,
	tokenManager *token.Manager,
	refreshTokenService *user.RefreshTokenService,
	accountManagementService *user.AccountManagementService,
) *Server {
	return &Server{
		registrationService:      registrationService,
		authenticationService:    authenticationService,
		tokenManager:             tokenManager,
		refreshTokenService:      refreshTokenService,
		accountManagementService: accountManagementService,
	}
}

func (s *Server) Register(
	ctx context.Context,
	req *identityv1.RegisterRequest,
) (*identityv1.RegisterResponse, error) {
	if req == nil {
		return nil, status.Error(codes.InvalidArgument, "request is required")
	}

	result, err := s.registrationService.Register(
		ctx,
		req.GetEmail(),
		req.GetPassword(),
		req.GetDisplayName(),
	)
	if err != nil {
		switch {
		case errors.Is(err, user.ErrInvalidEmail):
			return nil, status.Error(codes.InvalidArgument, "email: invalid format")

		case errors.Is(err, user.ErrEmailAlreadyExists):
			return nil, status.Error(codes.AlreadyExists, "email: already exists")

		case errors.Is(err, user.ErrPasswordTooShort):
			return nil, status.Error(codes.InvalidArgument, "password: must contain at least 8 characters")

		case errors.Is(err, user.ErrInvalidDisplayName):
			return nil, status.Error(codes.InvalidArgument, "display_name: is required")

		default:
			return nil, status.Error(codes.Internal, "registration failed")
		}
	}

	return &identityv1.RegisterResponse{
		UserId:      result.ID,
		Email:       result.Email,
		DisplayName: result.DisplayName,
	}, nil
}

func (s *Server) Login(
	ctx context.Context,
	req *identityv1.LoginRequest,
) (*identityv1.LoginResponse, error) {
	if req == nil {
		return nil, status.Error(codes.InvalidArgument, "request is required")
	}

	result, err := s.authenticationService.Authenticate(
		ctx,
		req.GetEmail(),
		req.GetPassword(),
	)
	if err != nil {
		switch {
		case errors.Is(err, user.ErrInvalidCredentials):
			return nil, status.Error(codes.Unauthenticated, "invalid email or password")

		default:
			return nil, status.Error(codes.Internal, "authentication failed")
		}
	}

	accessToken, expiresAt, err := s.tokenManager.Generate(result.ID, result.Role)
	if err != nil {
		return nil, status.Error(codes.Internal, "token generation failed")
	}

	refreshToken, err := s.refreshTokenService.Issue(ctx, result.ID)
	if err != nil {
		return nil, status.Error(codes.Internal, "refresh token issuance failed")
	}

	return &identityv1.LoginResponse{
		AccessToken:      accessToken,
		UserId:           result.ID,
		Role:             result.Role,
		ExpiresAt:        expiresAt.Unix(),
		RefreshToken:     refreshToken.Token,
		RefreshExpiresAt: refreshToken.ExpiresAt.Unix(),
	}, nil
}

func (s *Server) RefreshToken(
	ctx context.Context,
	req *identityv1.RefreshTokenRequest,
) (*identityv1.RefreshTokenResponse, error) {
	if req == nil {
		return nil, status.Error(codes.InvalidArgument, "request is required")
	}

	rotatedToken, err := s.refreshTokenService.Rotate(ctx, req.GetRefreshToken())
	if err != nil {
		switch {
		case errors.Is(err, user.ErrInvalidRefreshToken),
			errors.Is(err, user.ErrRefreshTokenReused):
			return nil, status.Error(codes.Unauthenticated, "invalid refresh token")
		default:
			return nil, status.Error(codes.Internal, "refresh token rotation failed")
		}
	}

	accessToken, expiresAt, err := s.tokenManager.Generate(
		rotatedToken.User.ID,
		rotatedToken.User.Role,
	)
	if err != nil {
		return nil, status.Error(codes.Internal, "token generation failed")
	}

	return &identityv1.RefreshTokenResponse{
		AccessToken:      accessToken,
		RefreshToken:     rotatedToken.Token,
		UserId:           rotatedToken.User.ID,
		Role:             rotatedToken.User.Role,
		ExpiresAt:        expiresAt.Unix(),
		RefreshExpiresAt: rotatedToken.ExpiresAt.Unix(),
	}, nil
}

func (s *Server) Logout(
	ctx context.Context,
	req *identityv1.LogoutRequest,
) (*identityv1.LogoutResponse, error) {
	if req == nil {
		return nil, status.Error(codes.InvalidArgument, "request is required")
	}

	if err := s.refreshTokenService.Revoke(ctx, req.GetRefreshToken()); err != nil {
		if errors.Is(err, user.ErrInvalidRefreshToken) {
			return nil, status.Error(codes.InvalidArgument, "refresh_token is required")
		}
		return nil, status.Error(codes.Internal, "logout failed")
	}

	return &identityv1.LogoutResponse{Success: true}, nil
}

func (s *Server) SetAccountStatus(
	ctx context.Context,
	req *identityv1.SetAccountStatusRequest,
) (*identityv1.SetAccountStatusResponse, error) {
	if req == nil {
		return nil, status.Error(codes.InvalidArgument, "request is required")
	}

	if req.GetUserId() == "" {
		return nil, status.Error(codes.InvalidArgument, "user_id is required")
	}

	requesterID, requesterRole, err := requesterFromContext(ctx)
	if err != nil {
		return nil, err
	}

	err = s.accountManagementService.SetActive(
		ctx,
		requesterID,
		requesterRole,
		req.GetUserId(),
		req.GetIsActive(),
	)
	if err != nil {
		switch {
		case errors.Is(err, user.ErrPermissionDenied):
			return nil, status.Error(codes.PermissionDenied, "administrator role required")

		case errors.Is(err, user.ErrCannotDeactivateSelf):
			return nil, status.Error(codes.FailedPrecondition, "cannot deactivate own account")

		case errors.Is(err, user.ErrUserNotFound):
			return nil, status.Error(codes.NotFound, "user not found")

		default:
			return nil, status.Error(codes.Internal, "account status update failed")
		}
	}

	return &identityv1.SetAccountStatusResponse{
		UserId:   req.GetUserId(),
		IsActive: req.GetIsActive(),
	}, nil
}

func (s *Server) SetUserRole(
	ctx context.Context,
	req *identityv1.SetUserRoleRequest,
) (*identityv1.SetUserRoleResponse, error) {
	if req == nil {
		return nil, status.Error(codes.InvalidArgument, "request is required")
	}

	if req.GetUserId() == "" {
		return nil, status.Error(codes.InvalidArgument, "user_id is required")
	}

	_, requesterRole, err := requesterFromContext(ctx)
	if err != nil {
		return nil, err
	}

	err = s.accountManagementService.SetRole(
		ctx,
		requesterRole,
		req.GetUserId(),
		req.GetRole(),
	)
	if err != nil {
		switch {
		case errors.Is(err, user.ErrPermissionDenied):
			return nil, status.Error(codes.PermissionDenied, "administrator role required")

		case errors.Is(err, user.ErrInvalidRole):
			return nil, status.Error(codes.InvalidArgument, "invalid role")

		case errors.Is(err, user.ErrUserNotFound):
			return nil, status.Error(codes.NotFound, "user not found")

		default:
			return nil, status.Error(codes.Internal, "user role update failed")
		}
	}

	return &identityv1.SetUserRoleResponse{
		UserId: req.GetUserId(),
		Role:   req.GetRole(),
	}, nil
}

func (s *Server) GetUser(
	ctx context.Context,
	req *identityv1.GetUserRequest,
) (*identityv1.GetUserResponse, error) {
	if req == nil {
		return nil, status.Error(codes.InvalidArgument, "request is required")
	}

	userID := strings.TrimSpace(req.GetUserId())
	if userID == "" {
		return nil, status.Error(codes.InvalidArgument, "user_id is required")
	}

	foundUser, err := s.accountManagementService.GetUser(ctx, userID)
	if err != nil {
		if errors.Is(err, user.ErrUserNotFound) {
			return nil, status.Error(codes.NotFound, "user not found")
		}

		return nil, status.Error(codes.Internal, "user lookup failed")
	}

	return &identityv1.GetUserResponse{
		UserId:      foundUser.ID,
		Email:       foundUser.Email,
		DisplayName: foundUser.DisplayName,
		Role:        foundUser.Role,
		IsActive:    foundUser.IsActive,
	}, nil
}

func requesterFromContext(ctx context.Context) (string, string, error) {
	md, ok := metadata.FromIncomingContext(ctx)
	if !ok {
		return "", "", status.Error(codes.Unauthenticated, "missing caller metadata")
	}

	userIDs := md.Get("user_id")
	roles := md.Get("role")

	if len(userIDs) == 0 || userIDs[0] == "" ||
		len(roles) == 0 || roles[0] == "" {
		return "", "", status.Error(codes.Unauthenticated, "missing caller metadata")
	}

	return userIDs[0], roles[0], nil
}
