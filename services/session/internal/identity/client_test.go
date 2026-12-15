package identity

import (
	"context"
	"net"
	"testing"
	"time"

	identityv1 "github.com/live-quiz-platform/live-quiz/services/session/api/identity/v1"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"
	"google.golang.org/grpc/test/bufconn"
)

const bufSize = 1024 * 1024

type fakeIdentityServer struct {
	identityv1.UnimplementedIdentityServiceServer
	user *identityv1.GetUserResponse
}

func (s *fakeIdentityServer) GetUser(
	_ context.Context,
	req *identityv1.GetUserRequest,
) (*identityv1.GetUserResponse, error) {
	if s.user == nil || s.user.GetUserId() != req.GetUserId() {
		return nil, errUserNotFound()
	}
	return s.user, nil
}

func errUserNotFound() error {
	return status.Error(codes.NotFound, "user not found")
}

func startFakeIdentity(t *testing.T, user *identityv1.GetUserResponse) *grpc.ClientConn {
	t.Helper()

	listener := bufconn.Listen(bufSize)
	server := grpc.NewServer()
	identityv1.RegisterIdentityServiceServer(server, &fakeIdentityServer{user: user})

	go func() {
		_ = server.Serve(listener)
	}()
	t.Cleanup(server.Stop)

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	connection, err := grpc.DialContext(
		ctx,
		"bufnet",
		grpc.WithContextDialer(func(context.Context, string) (net.Conn, error) {
			return listener.Dial()
		}),
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithBlock(),
	)
	if err != nil {
		t.Fatalf("dial fake identity: %v", err)
	}
	t.Cleanup(func() {
		_ = connection.Close()
	})

	return connection
}

func TestGetUser_MapsFields(t *testing.T) {
	connection := startFakeIdentity(t, &identityv1.GetUserResponse{
		UserId:      "prof-1",
		Email:       "prof@example.com",
		DisplayName: "Prof Test",
		Role:        "professor",
		IsActive:    true,
	})

	client := NewClient(connection)
	user, err := client.GetUser(context.Background(), "prof-1")
	if err != nil {
		t.Fatalf("GetUser: %v", err)
	}

	if user.UserID != "prof-1" {
		t.Errorf("expected user id prof-1, got %s", user.UserID)
	}
	if user.DisplayName != "Prof Test" {
		t.Errorf("expected display name Prof Test, got %s", user.DisplayName)
	}
	if user.Role != "professor" {
		t.Errorf("expected role professor, got %s", user.Role)
	}
	if !user.IsActive {
		t.Error("expected active user")
	}
}

func TestGetUser_MapsInactiveStudent(t *testing.T) {
	connection := startFakeIdentity(t, &identityv1.GetUserResponse{
		UserId:      "student-1",
		DisplayName: "Student Test",
		Role:        "student",
		IsActive:    false,
	})

	client := NewClient(connection)
	user, err := client.GetUser(context.Background(), "student-1")
	if err != nil {
		t.Fatalf("GetUser: %v", err)
	}

	if user.DisplayName != "Student Test" {
		t.Errorf("unexpected display name: %s", user.DisplayName)
	}
	if user.Role != "student" {
		t.Errorf("unexpected role: %s", user.Role)
	}
	if user.IsActive {
		t.Error("expected inactive user")
	}
}

func TestGetUser_IdentityFailureIsUnavailable(t *testing.T) {
	connection, err := grpc.Dial(
		"127.0.0.1:1",
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		t.Fatalf("create identity connection: %v", err)
	}
	t.Cleanup(func() {
		_ = connection.Close()
	})

	client := NewClient(connection)
	ctx, cancel := context.WithTimeout(context.Background(), 500*time.Millisecond)
	defer cancel()

	_, err = client.GetUser(ctx, "prof-1")
	if err == nil {
		t.Fatal("expected identity failure")
	}
	if status.Code(err) != codes.Unavailable {
		t.Fatalf("GetUser error code = %v, want Unavailable", status.Code(err))
	}
}

func TestGetUser_NotFoundIsNotUnavailable(t *testing.T) {
	connection := startFakeIdentity(t, nil)

	client := NewClient(connection)
	_, err := client.GetUser(context.Background(), "missing-user")
	if err == nil {
		t.Fatal("expected not found")
	}
	if status.Code(err) != codes.NotFound {
		t.Fatalf("GetUser error code = %v, want NotFound", status.Code(err))
	}
}
