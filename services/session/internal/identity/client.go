package identity

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"os"

	identityv1 "github.com/live-quiz-platform/live-quiz/services/session/api/identity/v1"
	"github.com/live-quiz-platform/live-quiz/services/session/internal/config"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials"
	"google.golang.org/grpc/status"
)

type User struct {
	UserID      string
	DisplayName string
	Role        string
	IsActive    bool
}

type Client struct {
	stub identityv1.IdentityServiceClient
}

func NewClient(connection grpc.ClientConnInterface) *Client {
	return &Client{
		stub: identityv1.NewIdentityServiceClient(connection),
	}
}

func Dial(cfg config.IdentityConfig) (*grpc.ClientConn, *Client, error) {
	credentials, err := tlsCredentials(cfg)
	if err != nil {
		return nil, nil, err
	}

	connection, err := grpc.NewClient(
		cfg.URL,
		grpc.WithTransportCredentials(credentials),
	)
	if err != nil {
		return nil, nil, fmt.Errorf("connect to identity: %w", err)
	}

	return connection, NewClient(connection), nil
}

func (c *Client) GetUser(ctx context.Context, userID string) (User, error) {
	response, err := c.stub.GetUser(ctx, &identityv1.GetUserRequest{UserId: userID})
	if err != nil {
		if status.Code(err) == codes.NotFound ||
			status.Code(err) == codes.InvalidArgument {
			return User{}, err
		}
		return User{}, status.Error(codes.Unavailable, "identity service is unavailable")
	}

	return User{
		UserID:      response.GetUserId(),
		DisplayName: response.GetDisplayName(),
		Role:        response.GetRole(),
		IsActive:    response.GetIsActive(),
	}, nil
}

func tlsCredentials(cfg config.IdentityConfig) (credentials.TransportCredentials, error) {
	caBytes, err := os.ReadFile(cfg.TLSCAFile)
	if err != nil {
		return nil, fmt.Errorf("read identity TLS CA file: %w", err)
	}

	roots := x509.NewCertPool()
	if !roots.AppendCertsFromPEM(caBytes) {
		return nil, fmt.Errorf("parse identity TLS CA file")
	}

	return credentials.NewTLS(&tls.Config{
		RootCAs:    roots,
		ServerName: cfg.TLSServerName,
		MinVersion: tls.VersionTLS12,
	}), nil
}
