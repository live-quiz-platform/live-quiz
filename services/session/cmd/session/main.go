package main

import (
	"context"
	"fmt"
	"log"
	"net"
	"os"
	"os/signal"
	"syscall"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials"
	"google.golang.org/grpc/health"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/reflection"

	sessionv1 "github.com/live-quiz-platform/live-quiz/services/session/api/session/v1"
	"github.com/live-quiz-platform/live-quiz/services/session/internal/config"
	"github.com/live-quiz-platform/live-quiz/services/session/internal/database"
	"github.com/live-quiz-platform/live-quiz/services/session/internal/identity"
	"github.com/live-quiz-platform/live-quiz/services/session/internal/quizbank"
	"github.com/live-quiz-platform/live-quiz/services/session/internal/session/postgres"
	"github.com/live-quiz-platform/live-quiz/services/session/internal/transport/grpcserver"
)

func main() {
	if err := run(); err != nil {
		log.Fatalf("session service failed: %v", err)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	startupCtx, cancel := context.WithTimeout(
		context.Background(),
		5*time.Second,
	)
	defer cancel()

	pool, err := database.NewPostgresPool(startupCtx, cfg.Postgres)
	if err != nil {
		return err
	}
	defer pool.Close()

	identityConn, identityClient, err := identity.Dial(cfg.Identity)
	if err != nil {
		return err
	}
	defer identityConn.Close()
	if identityClient == nil {
		return fmt.Errorf("identity client is required")
	}

	quizConn, quizClient, err := quizbank.Dial(cfg.QuizBank)
	if err != nil {
		return err
	}
	defer quizConn.Close()
	if quizClient == nil {
		return fmt.Errorf("quiz-bank client is required")
	}

	grpcServer, healthServer, err := newGRPCServer(cfg.GRPC)
	if err != nil {
		return err
	}

	sessionServer := grpcserver.NewServer(
		identityClient,
		quizClient,
		postgres.NewRepository(pool),
	)
	sessionv1.RegisterSessionServiceServer(grpcServer, sessionServer)

	clockCtx, stopClock := context.WithCancel(context.Background())
	defer stopClock()
	go sessionServer.RunDeadlineClock(clockCtx)

	listener, err := net.Listen(
		"tcp",
		fmt.Sprintf(":%d", cfg.GRPC.Port),
	)
	if err != nil {
		return fmt.Errorf("start gRPC listener: %w", err)
	}

	log.Printf("session gRPC server listening on port %d", cfg.GRPC.Port)

	serveErr := make(chan error, 1)

	go func() {
		serveErr <- grpcServer.Serve(listener)
	}()

	log.Println("session service initialized successfully")

	shutdownCtx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer stop()

	select {
	case <-shutdownCtx.Done():
		log.Println("session service shutting down")

		setHealthStatus(healthServer, healthpb.HealthCheckResponse_NOT_SERVING)
		grpcServer.GracefulStop()
		return nil

	case err := <-serveErr:
		if err == nil {
			return fmt.Errorf("gRPC server stopped unexpectedly")
		}
		return fmt.Errorf("gRPC server stopped unexpectedly: %w", err)
	}
}

func newGRPCServer(cfg config.GRPCConfig) (*grpc.Server, *health.Server, error) {
	transportCredentials, err := credentials.NewServerTLSFromFile(
		cfg.TLSCertFile,
		cfg.TLSKeyFile,
	)
	if err != nil {
		return nil, nil, fmt.Errorf("load gRPC TLS credentials: %w", err)
	}

	grpcServer := grpc.NewServer(
		grpc.Creds(transportCredentials),
		grpc.UnaryInterceptor(grpcserver.IdentityInterceptor),
		grpc.StreamInterceptor(grpcserver.StreamIdentityInterceptor),
	)

	healthServer := health.NewServer()
	healthpb.RegisterHealthServer(grpcServer, healthServer)
	reflection.Register(grpcServer)
	setHealthStatus(healthServer, healthpb.HealthCheckResponse_SERVING)

	return grpcServer, healthServer, nil
}

func setHealthStatus(
	healthServer *health.Server,
	status healthpb.HealthCheckResponse_ServingStatus,
) {
	healthServer.SetServingStatus("", status)
	healthServer.SetServingStatus("session.v1.SessionService", status)
}
