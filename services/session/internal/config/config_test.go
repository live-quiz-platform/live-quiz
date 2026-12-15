package config

import "testing"

func setValidEnv(t *testing.T) {
	t.Helper()

	t.Setenv("POSTGRES_DB_PORT", "5432")
	t.Setenv("POSTGRES_HOST", "localhost")
	t.Setenv("POSTGRES_USER_SESSION", "session_app")
	t.Setenv("SESSION_DB_PASSWORD", "secret_pass")
	t.Setenv("POSTGRES_SESSION_DB", "session_db")
	t.Setenv("POSTGRES_SSL_MODE", "disable")
	t.Setenv("SESSION_GRPC_PORT", "50054")
	t.Setenv("SESSION_TLS_CERT_FILE", "/run/session-tls/session.crt")
	t.Setenv("SESSION_TLS_KEY_FILE", "/run/session-tls/session.key")
	t.Setenv("IDENTITY_GRPC_URL", "identity:50051")
	t.Setenv("IDENTITY_TLS_CA_FILE", "/run/identity-tls/ca.crt")
	t.Setenv("IDENTITY_TLS_SERVER_NAME", "identity")
	t.Setenv("QUIZ_BANK_GRPC_URL", "quiz-bank:50052")
}

func TestLoad_Success(t *testing.T) {
	setValidEnv(t)

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Unexpected error: %v", err)
	}

	if cfg.Postgres.Host != "localhost" {
		t.Errorf("Expected PostgreSQL host localhost, got %s", cfg.Postgres.Host)
	}
	if cfg.Postgres.Port != 5432 {
		t.Errorf("Expected PostgreSQL port 5432, got %d", cfg.Postgres.Port)
	}
	if cfg.Postgres.User != "session_app" {
		t.Errorf("Expected user session_app, got %s", cfg.Postgres.User)
	}
	if cfg.GRPC.Port != 50054 {
		t.Errorf("Expected gRPC port 50054, got %d", cfg.GRPC.Port)
	}
	if cfg.Identity.URL != "identity:50051" {
		t.Errorf("Unexpected identity gRPC URL: %s", cfg.Identity.URL)
	}
	if cfg.QuizBank.URL != "quiz-bank:50052" {
		t.Errorf("Unexpected quiz-bank gRPC URL: %s", cfg.QuizBank.URL)
	}
	if cfg.Identity.TLSCAFile != "/run/identity-tls/ca.crt" {
		t.Errorf("Unexpected identity TLS CA file: %s", cfg.Identity.TLSCAFile)
	}
	if cfg.Identity.TLSServerName != "identity" {
		t.Errorf("Unexpected identity TLS server name: %s", cfg.Identity.TLSServerName)
	}
}

func TestLoad_MissingPostgres(t *testing.T) {
	tests := []struct {
		name    string
		envName string
		wantErr string
	}{
		{
			name:    "host",
			envName: "POSTGRES_HOST",
			wantErr: "missing required environment variable: POSTGRES_HOST",
		},
		{
			name:    "user",
			envName: "POSTGRES_USER_SESSION",
			wantErr: "missing required environment variable: POSTGRES_USER_SESSION",
		},
		{
			name:    "password",
			envName: "SESSION_DB_PASSWORD",
			wantErr: "missing required environment variable: SESSION_DB_PASSWORD",
		},
		{
			name:    "database",
			envName: "POSTGRES_SESSION_DB",
			wantErr: "missing required environment variable: POSTGRES_SESSION_DB",
		},
		{
			name:    "ssl mode",
			envName: "POSTGRES_SSL_MODE",
			wantErr: "missing required environment variable: POSTGRES_SSL_MODE",
		},
		{
			name:    "port",
			envName: "POSTGRES_DB_PORT",
			wantErr: "missing required environment variable: POSTGRES_DB_PORT",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			setValidEnv(t)
			t.Setenv(tt.envName, "")

			_, err := Load()
			if err == nil || err.Error() != tt.wantErr {
				t.Fatalf("Load() error = %v, want %q", err, tt.wantErr)
			}
		})
	}
}

func TestLoad_MissingGRPC(t *testing.T) {
	tests := []struct {
		name    string
		envName string
		wantErr string
	}{
		{
			name:    "port",
			envName: "SESSION_GRPC_PORT",
			wantErr: "missing required environment variable: SESSION_GRPC_PORT",
		},
		{
			name:    "certificate file",
			envName: "SESSION_TLS_CERT_FILE",
			wantErr: "missing required environment variable: SESSION_TLS_CERT_FILE",
		},
		{
			name:    "key file",
			envName: "SESSION_TLS_KEY_FILE",
			wantErr: "missing required environment variable: SESSION_TLS_KEY_FILE",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			setValidEnv(t)
			t.Setenv(tt.envName, "")

			_, err := Load()
			if err == nil || err.Error() != tt.wantErr {
				t.Fatalf("Load() error = %v, want %q", err, tt.wantErr)
			}
		})
	}
}

func TestLoad_MissingIdentityAndQuizBank(t *testing.T) {
	tests := []struct {
		name    string
		envName string
		wantErr string
	}{
		{
			name:    "identity URL",
			envName: "IDENTITY_GRPC_URL",
			wantErr: "missing required environment variable: IDENTITY_GRPC_URL",
		},
		{
			name:    "identity TLS CA file",
			envName: "IDENTITY_TLS_CA_FILE",
			wantErr: "missing required environment variable: IDENTITY_TLS_CA_FILE",
		},
		{
			name:    "identity TLS server name",
			envName: "IDENTITY_TLS_SERVER_NAME",
			wantErr: "missing required environment variable: IDENTITY_TLS_SERVER_NAME",
		},
		{
			name:    "quiz-bank URL",
			envName: "QUIZ_BANK_GRPC_URL",
			wantErr: "missing required environment variable: QUIZ_BANK_GRPC_URL",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			setValidEnv(t)
			t.Setenv(tt.envName, "")

			_, err := Load()
			if err == nil || err.Error() != tt.wantErr {
				t.Fatalf("Load() error = %v, want %q", err, tt.wantErr)
			}
		})
	}
}

func TestLoad_InvalidPort(t *testing.T) {
	tests := []struct {
		name    string
		envName string
		value   string
		wantErr string
	}{
		{
			name:    "PostgreSQL port is not a number",
			envName: "POSTGRES_DB_PORT",
			value:   "abc",
			wantErr: "invalid POSTGRES_DB_PORT: abc",
		},
		{
			name:    "gRPC port is out of range",
			envName: "SESSION_GRPC_PORT",
			value:   "0",
			wantErr: "invalid SESSION_GRPC_PORT: 0",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			setValidEnv(t)
			t.Setenv(tt.envName, tt.value)

			_, err := Load()
			if err == nil || err.Error() != tt.wantErr {
				t.Fatalf("Load() error = %v, want %q", err, tt.wantErr)
			}
		})
	}
}
