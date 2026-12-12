package grpcserver

import (
	"context"
	"errors"
	"testing"
	"time"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"

	identityv1 "github.com/live-quiz-platform/live-quiz/services/identity/api/identity/v1"
	"github.com/live-quiz-platform/live-quiz/services/identity/internal/token"
	"github.com/live-quiz-platform/live-quiz/services/identity/internal/user"
)

type mockUserRepository struct {
	createdUser         user.User
	foundUser           user.User
	rotatedUser         user.User
	err                 error
	rotationErr         error
	revokeErr           error
	called              bool
	refreshTokenCalled  bool
	rotateTokenCalled   bool
	revokeTokenCalled   bool
	createdRefreshToken user.RefreshToken
	setActiveCalled     bool
	updateRoleCalled    bool
	setActiveUserID     string
	setActiveValue      bool
	updatedUserID       string
	updatedRole         string
	setActiveErr        error
	updateRoleErr       error
}

func newTestServer(repository *mockUserRepository) *Server {
	registrationService := user.NewRegistrationService(repository)
	authenticationService := user.NewAuthenticationService(repository)

	tokenManager, err := token.NewManager(
		"this-is-a-test-secret-with-at-least-32-characters",
		15*time.Minute,
	)
	if err != nil {
		panic(err)
	}

	refreshTokenService, err := user.NewRefreshTokenService(
		repository,
		7*24*time.Hour,
	)
	if err != nil {
		panic(err)
	}

	accountManagementService := user.NewAccountManagementService(repository)

	return NewServer(
		registrationService,
		authenticationService,
		tokenManager,
		refreshTokenService,
		accountManagementService,
	)
}

func (m *mockUserRepository) Create(
	ctx context.Context,
	newUser user.User,
) (user.User, error) {
	m.called = true
	m.createdUser = newUser

	if m.err != nil {
		return user.User{}, m.err
	}

	newUser.ID = "test-user-id"
	newUser.CreatedAt = time.Now()

	return newUser, nil
}

func (m *mockUserRepository) FindByEmail(
	ctx context.Context,
	email string,
) (user.User, error) {
	if m.err != nil {
		return user.User{}, m.err
	}

	if m.foundUser.ID == "" {
		return user.User{}, user.ErrInvalidCredentials
	}

	return m.foundUser, nil
}

func (m *mockUserRepository) CreateRefreshToken(
	ctx context.Context,
	refreshToken user.RefreshToken,
) error {
	m.refreshTokenCalled = true
	m.createdRefreshToken = refreshToken
	return nil
}

func (m *mockUserRepository) RotateRefreshToken(
	ctx context.Context,
	currentTokenHash string,
	newTokenHash string,
	expiresAt time.Time,
) (user.User, error) {
	m.rotateTokenCalled = true
	if m.rotationErr != nil {
		return user.User{}, m.rotationErr
	}
	return m.rotatedUser, nil
}

func (m *mockUserRepository) RevokeRefreshToken(
	ctx context.Context,
	tokenHash string,
) error {
	m.revokeTokenCalled = true
	if m.revokeErr != nil {
		return m.revokeErr
	}
	return nil
}

func TestRegister_Success(t *testing.T) {
	repository := &mockUserRepository{}
	server := newTestServer(repository)

	response, err := server.Register(context.Background(), &identityv1.RegisterRequest{
		Email:       "student@example.com",
		Password:    "securepass123",
		DisplayName: "Student Test",
	})

	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}

	if response == nil {
		t.Fatal("expected a response, got nil")
	}

	if response.UserId != "test-user-id" {
		t.Errorf("expected user ID test-user-id, got %s", response.UserId)
	}

	if response.Email != "student@example.com" {
		t.Errorf("unexpected email: %s", response.Email)
	}

	if response.DisplayName != "Student Test" {
		t.Errorf("unexpected display name: %s", response.DisplayName)
	}

	if !repository.called {
		t.Error("expected repository Create to be called")
	}

	if repository.createdUser.PasswordHash == "" {
		t.Error("expected password to be hashed")
	}

	if repository.createdUser.PasswordHash == "securepass123" {
		t.Error("password must not be stored in plain text")
	}
}

func TestRegister_Errors(t *testing.T) {
	tests := []struct {
		name            string
		request         *identityv1.RegisterRequest
		repositoryErr   error
		expectedCode    codes.Code
		expectedMessage string
	}{
		{
			name: "invalid email",
			request: &identityv1.RegisterRequest{
				Email:       "invalid-email",
				Password:    "securepass123",
				DisplayName: "Student",
			},
			expectedCode:    codes.InvalidArgument,
			expectedMessage: "email: invalid format",
		},
		{
			name: "password too short",
			request: &identityv1.RegisterRequest{
				Email:       "student@example.com",
				Password:    "short",
				DisplayName: "Student",
			},
			expectedCode:    codes.InvalidArgument,
			expectedMessage: "password: must contain at least 8 characters",
		},
		{
			name: "display name required",
			request: &identityv1.RegisterRequest{
				Email:       "student@example.com",
				Password:    "securepass123",
				DisplayName: "   ",
			},
			expectedCode:    codes.InvalidArgument,
			expectedMessage: "display_name: is required",
		},
		{
			name: "email already exists",
			request: &identityv1.RegisterRequest{
				Email:       "student@example.com",
				Password:    "securepass123",
				DisplayName: "Student",
			},
			repositoryErr:   user.ErrEmailAlreadyExists,
			expectedCode:    codes.AlreadyExists,
			expectedMessage: "email: already exists",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repository := &mockUserRepository{
				err: tt.repositoryErr,
			}

			server := newTestServer(repository)

			_, err := server.Register(context.Background(), tt.request)

			if err == nil {
				t.Fatal("expected an error, got nil")
			}

			if status.Code(err) != tt.expectedCode {
				t.Errorf("expected code %v, got %v",
					tt.expectedCode, status.Code(err))
			}

			if status.Convert(err).Message() != tt.expectedMessage {
				t.Errorf("expected message %q, got %q",
					tt.expectedMessage, status.Convert(err).Message())
			}
		})
	}
}

func TestRegister_NilRequest(t *testing.T) {
	server := newTestServer(&mockUserRepository{})

	_, err := server.Register(context.Background(), nil)

	if status.Code(err) != codes.InvalidArgument {
		t.Errorf("expected InvalidArgument, got %v", status.Code(err))
	}
}

func TestLogin_Success(t *testing.T) {
	password := "securepass123"

	passwordHash, err := user.HashPassword(password)
	if err != nil {
		t.Fatalf("failed to hash password: %v", err)
	}

	repository := &mockUserRepository{
		foundUser: user.User{
			ID:           "test-user-id",
			Email:        "student@example.com",
			PasswordHash: passwordHash,
			DisplayName:  "Student Test",
			Role:         "student",
			IsActive:     true,
			CreatedAt:    time.Now(),
		},
	}

	server := newTestServer(repository)

	response, err := server.Login(context.Background(), &identityv1.LoginRequest{
		Email:    "student@example.com",
		Password: password,
	})

	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}

	if response == nil {
		t.Fatal("expected a response, got nil")
	}

	if response.AccessToken == "" {
		t.Error("expected an access token")
	}

	if response.UserId != "test-user-id" {
		t.Errorf("expected user ID test-user-id, got %s", response.UserId)
	}

	if response.Role != "student" {
		t.Errorf("expected role student, got %s", response.Role)
	}

	if response.ExpiresAt <= time.Now().Unix() {
		t.Error("expected expiration time to be in the future")
	}

	if response.RefreshToken == "" {
		t.Error("expected a refresh token")
	}

	if response.RefreshExpiresAt <= time.Now().Unix() {
		t.Error("expected refresh token expiration time to be in the future")
	}

	if !repository.refreshTokenCalled {
		t.Error("expected refresh token to be persisted")
	}
}

func TestLogin_InactiveUser(t *testing.T) {
	password := "securepass123"

	passwordHash, err := user.HashPassword(password)
	if err != nil {
		t.Fatalf("failed to hash password: %v", err)
	}

	repository := &mockUserRepository{
		foundUser: user.User{
			ID:           "test-user-id",
			Email:        "student@example.com",
			PasswordHash: passwordHash,
			DisplayName:  "Student Test",
			Role:         "student",
			IsActive:     false,
			CreatedAt:    time.Now(),
		},
	}

	server := newTestServer(repository)

	_, err = server.Login(context.Background(), &identityv1.LoginRequest{
		Email:    "student@example.com",
		Password: password,
	})

	if err == nil {
		t.Fatal("expected error for inactive user, got nil")
	}

	if status.Code(err) != codes.Unauthenticated {
		t.Errorf("expected Unauthenticated, got %v", status.Code(err))
	}

	if status.Convert(err).Message() != "invalid email or password" {
		t.Errorf("unexpected error message: %v", status.Convert(err).Message())
	}

	if repository.refreshTokenCalled {
		t.Error("expected no refresh token to be persisted for inactive user")
	}
}

func TestRefreshToken_Success(t *testing.T) {
	repository := &mockUserRepository{
		rotatedUser: user.User{
			ID:   "test-user-id",
			Role: "student",
		},
	}
	server := newTestServer(repository)

	response, err := server.RefreshToken(
		context.Background(),
		&identityv1.RefreshTokenRequest{RefreshToken: "current-refresh-token"},
	)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if response.AccessToken == "" || response.RefreshToken == "" {
		t.Fatal("expected access and refresh tokens")
	}
	if response.UserId != "test-user-id" || response.Role != "student" {
		t.Errorf("unexpected refreshed identity: user=%q role=%q", response.UserId, response.Role)
	}
	if response.ExpiresAt <= time.Now().Unix() ||
		response.RefreshExpiresAt <= time.Now().Unix() {
		t.Error("expected token expirations to be in the future")
	}
	if !repository.rotateTokenCalled {
		t.Error("expected refresh token rotation")
	}
}

func TestRefreshToken_InvalidToken(t *testing.T) {
	repository := &mockUserRepository{
		rotationErr: user.ErrInvalidRefreshToken,
	}
	server := newTestServer(repository)

	_, err := server.RefreshToken(
		context.Background(),
		&identityv1.RefreshTokenRequest{RefreshToken: "invalid"},
	)
	if status.Code(err) != codes.Unauthenticated {
		t.Errorf("expected Unauthenticated, got %v", status.Code(err))
	}
}

func TestLogout_Success(t *testing.T) {
	repository := &mockUserRepository{}
	server := newTestServer(repository)

	response, err := server.Logout(
		context.Background(),
		&identityv1.LogoutRequest{RefreshToken: "refresh-token"},
	)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if !response.Success {
		t.Error("expected successful logout")
	}
	if !repository.revokeTokenCalled {
		t.Error("expected refresh token family revocation")
	}
}

func TestLogin_InvalidPassword(t *testing.T) {
	passwordHash, err := user.HashPassword("correct-password")
	if err != nil {
		t.Fatalf("failed to hash password: %v", err)
	}

	repository := &mockUserRepository{
		foundUser: user.User{
			ID:           "test-user-id",
			Email:        "student@example.com",
			PasswordHash: passwordHash,
			DisplayName:  "Student Test",
			Role:         "student",
			IsActive:     true,
		},
	}

	server := newTestServer(repository)

	_, err = server.Login(context.Background(), &identityv1.LoginRequest{
		Email:    "student@example.com",
		Password: "wrong-password",
	})

	if status.Code(err) != codes.Unauthenticated {
		t.Errorf("expected Unauthenticated, got %v", status.Code(err))
	}

	if status.Convert(err).Message() != "invalid email or password" {
		t.Errorf("unexpected error message: %v", status.Convert(err).Message())
	}
}

func TestLogin_UnknownEmail(t *testing.T) {
	repository := &mockUserRepository{}

	server := newTestServer(repository)

	_, err := server.Login(context.Background(), &identityv1.LoginRequest{
		Email:    "unknown@example.com",
		Password: "securepass123",
	})

	if status.Code(err) != codes.Unauthenticated {
		t.Errorf("expected Unauthenticated, got %v", status.Code(err))
	}

	if status.Convert(err).Message() != "invalid email or password" {
		t.Errorf("unexpected error message: %v", status.Convert(err).Message())
	}
}

func TestLogin_NilRequest(t *testing.T) {
	server := newTestServer(&mockUserRepository{})

	_, err := server.Login(context.Background(), nil)

	if status.Code(err) != codes.InvalidArgument {
		t.Errorf("expected InvalidArgument, got %v", status.Code(err))
	}

	if status.Convert(err).Message() != "request is required" {
		t.Errorf("unexpected error message: %v", status.Convert(err).Message())
	}
}

func TestLogin_RepositoryError(t *testing.T) {
	repository := &mockUserRepository{
		err: errors.New("database connection failed"),
	}

	server := newTestServer(repository)

	_, err := server.Login(context.Background(), &identityv1.LoginRequest{
		Email:    "student@example.com",
		Password: "securepass123",
	})

	if status.Code(err) != codes.Internal {
		t.Errorf("expected Internal, got %v", status.Code(err))
	}

	if status.Convert(err).Message() != "authentication failed" {
		t.Errorf("unexpected error message: %v", status.Convert(err).Message())
	}
}

func (m *mockUserRepository) SetActive(
	ctx context.Context,
	userID string,
	isActive bool,
) error {
	m.setActiveCalled = true
	m.setActiveUserID = userID
	m.setActiveValue = isActive
	return m.setActiveErr
}

func (m *mockUserRepository) UpdateRole(
	ctx context.Context,
	userID string,
	role string,
) error {
	m.updateRoleCalled = true
	m.updatedUserID = userID
	m.updatedRole = role
	return m.updateRoleErr
}

func (m *mockUserRepository) FindByID(
	ctx context.Context,
	userID string,
) (user.User, error) {
	if m.err != nil {
		return user.User{}, m.err
	}

	if m.foundUser.ID == "" || m.foundUser.ID != userID {
		return user.User{}, user.ErrUserNotFound
	}

	return m.foundUser, nil
}

func contextWithCaller(userID, role string) context.Context {
	return metadata.NewIncomingContext(
		context.Background(),
		metadata.Pairs(
			"user_id", userID,
			"role", role,
		),
	)
}

func TestSetAccountStatus_Success(t *testing.T) {
	repository := &mockUserRepository{}
	server := newTestServer(repository)

	ctx := contextWithCaller("admin-id", "administrator")

	response, err := server.SetAccountStatus(
		ctx,
		&identityv1.SetAccountStatusRequest{
			UserId:   "student-id",
			IsActive: false,
		},
	)

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if response == nil {
		t.Fatal("expected a response, got nil")
	}

	if response.GetUserId() != "student-id" {
		t.Errorf("expected user_id student-id, got %s", response.GetUserId())
	}

	if response.GetIsActive() {
		t.Error("expected account to be inactive")
	}

	if !repository.setActiveCalled {
		t.Fatal("expected repository.SetActive to be called")
	}

	if repository.setActiveUserID != "student-id" {
		t.Errorf(
			"expected target user_id student-id, got %s",
			repository.setActiveUserID,
		)
	}

	if repository.setActiveValue {
		t.Error("expected is_active to be false")
	}
}

func TestSetAccountStatus_ForbiddenForNonAdmin(t *testing.T) {
	repository := &mockUserRepository{}
	server := newTestServer(repository)

	ctx := contextWithCaller("student-id", "student")

	_, err := server.SetAccountStatus(
		ctx,
		&identityv1.SetAccountStatusRequest{
			UserId:   "another-student-id",
			IsActive: false,
		},
	)

	if status.Code(err) != codes.PermissionDenied {
		t.Errorf("expected PermissionDenied, got %v", status.Code(err))
	}

	if repository.setActiveCalled {
		t.Error("repository.SetActive should not be called")
	}
}

func TestSetAccountStatus_CannotDeactivateSelf(t *testing.T) {
	repository := &mockUserRepository{}
	server := newTestServer(repository)

	ctx := contextWithCaller("admin-id", "administrator")

	_, err := server.SetAccountStatus(
		ctx,
		&identityv1.SetAccountStatusRequest{
			UserId:   "admin-id",
			IsActive: false,
		},
	)

	if status.Code(err) != codes.FailedPrecondition {
		t.Errorf("expected FailedPrecondition, got %v", status.Code(err))
	}

	if repository.setActiveCalled {
		t.Error("repository.SetActive should not be called")
	}
}

func TestSetAccountStatus_MissingMetadata(t *testing.T) {
	repository := &mockUserRepository{}
	server := newTestServer(repository)

	_, err := server.SetAccountStatus(
		context.Background(),
		&identityv1.SetAccountStatusRequest{
			UserId:   "student-id",
			IsActive: false,
		},
	)

	if status.Code(err) != codes.Unauthenticated {
		t.Errorf("expected Unauthenticated, got %v", status.Code(err))
	}

	if repository.setActiveCalled {
		t.Error("repository.SetActive should not be called")
	}
}

func TestSetUserRole_Success(t *testing.T) {
	repository := &mockUserRepository{}
	server := newTestServer(repository)

	ctx := contextWithCaller("admin-id", "administrator")

	response, err := server.SetUserRole(
		ctx,
		&identityv1.SetUserRoleRequest{
			UserId: "student-id",
			Role:   "professor",
		},
	)

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if response == nil {
		t.Fatal("expected a response, got nil")
	}

	if response.GetUserId() != "student-id" {
		t.Errorf("expected user_id student-id, got %s", response.GetUserId())
	}

	if response.GetRole() != "professor" {
		t.Errorf("expected role professor, got %s", response.GetRole())
	}

	if !repository.updateRoleCalled {
		t.Fatal("expected repository.UpdateRole to be called")
	}

	if repository.updatedUserID != "student-id" {
		t.Errorf("expected target user_id student-id, got %s", repository.updatedUserID)
	}

	if repository.updatedRole != "professor" {
		t.Errorf("expected updated role professor, got %s", repository.updatedRole)
	}
}

func TestSetUserRole_ForbiddenForNonAdmin(t *testing.T) {
	repository := &mockUserRepository{}
	server := newTestServer(repository)

	ctx := contextWithCaller("student-id", "student")

	_, err := server.SetUserRole(
		ctx,
		&identityv1.SetUserRoleRequest{
			UserId: "another-student-id",
			Role:   "professor",
		},
	)

	if status.Code(err) != codes.PermissionDenied {
		t.Errorf("expected PermissionDenied, got %v", status.Code(err))
	}

	if repository.updateRoleCalled {
		t.Error("repository.UpdateRole should not be called")
	}
}

func TestSetUserRole_MissingMetadata(t *testing.T) {
	repository := &mockUserRepository{}
	server := newTestServer(repository)

	_, err := server.SetUserRole(
		context.Background(),
		&identityv1.SetUserRoleRequest{
			UserId: "student-id",
			Role:   "professor",
		},
	)

	if status.Code(err) != codes.Unauthenticated {
		t.Errorf("expected Unauthenticated, got %v", status.Code(err))
	}

	if repository.updateRoleCalled {
		t.Error("repository.UpdateRole should not be called")
	}
}

func TestSetUserRole_InvalidRole(t *testing.T) {
	repository := &mockUserRepository{}
	server := newTestServer(repository)
	ctx := contextWithCaller("admin-id", "administrator")

	_, err := server.SetUserRole(
		ctx,
		&identityv1.SetUserRoleRequest{
			UserId: "student-id",
			Role:   "superuser",
		},
	)

	if status.Code(err) != codes.InvalidArgument {
		t.Errorf("expected InvalidArgument, got %v", status.Code(err))
	}

	if repository.updateRoleCalled {
		t.Error("repository.UpdateRole should not be called")
	}
}

func TestGetUser_Success(t *testing.T) {
	repository := &mockUserRepository{
		foundUser: user.User{
			ID:          "prof-1",
			Email:       "prof@example.com",
			DisplayName: "Prof Test",
			Role:        "professor",
			IsActive:    true,
		},
	}
	server := newTestServer(repository)

	response, err := server.GetUser(
		context.Background(),
		&identityv1.GetUserRequest{UserId: "prof-1"},
	)
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if response.GetUserId() != "prof-1" ||
		response.GetRole() != "professor" ||
		!response.GetIsActive() ||
		response.GetEmail() != "prof@example.com" {
		t.Errorf("unexpected response: %+v", response)
	}
}

func TestGetUser_NotFound(t *testing.T) {
	repository := &mockUserRepository{}
	server := newTestServer(repository)

	_, err := server.GetUser(
		context.Background(),
		&identityv1.GetUserRequest{UserId: "missing-id"},
	)

	if status.Code(err) != codes.NotFound {
		t.Errorf("expected NotFound, got %v", status.Code(err))
	}
}

func TestGetUser_MissingUserID(t *testing.T) {
	repository := &mockUserRepository{}
	server := newTestServer(repository)

	_, err := server.GetUser(
		context.Background(),
		&identityv1.GetUserRequest{UserId: "   "},
	)

	if status.Code(err) != codes.InvalidArgument {
		t.Errorf("expected InvalidArgument, got %v", status.Code(err))
	}
}
