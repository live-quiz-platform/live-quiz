package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

type Config struct {
	Postgres PostgresConfig
	GRPC     GRPCConfig
	Identity IdentityConfig
	QuizBank QuizBankConfig
}

type PostgresConfig struct {
	Host     string
	Port     int
	User     string
	Password string
	Database string
	SSLMode  string
}

type GRPCConfig struct {
	Port        int
	TLSCertFile string
	TLSKeyFile  string
}

type IdentityConfig struct {
	URL           string
	TLSCAFile     string
	TLSServerName string
}

type QuizBankConfig struct {
	URL string
}

func Load() (Config, error) {
	env := struct {
		PostgresHost          string
		PostgresPort          string
		PostgresUser          string
		PostgresPassword      string
		PostgresDatabase      string
		PostgresSSLMode       string
		GRPCPort              string
		GRPCTLSCertFile       string
		GRPCTLSKeyFile        string
		IdentityURL           string
		IdentityTLSCAFile     string
		IdentityTLSServerName string
		QuizBankURL           string
	}{
		PostgresHost:          strings.TrimSpace(os.Getenv("POSTGRES_HOST")),
		PostgresPort:          strings.TrimSpace(os.Getenv("POSTGRES_DB_PORT")),
		PostgresUser:          strings.TrimSpace(os.Getenv("POSTGRES_USER_SESSION")),
		PostgresPassword:      os.Getenv("SESSION_DB_PASSWORD"),
		PostgresDatabase:      strings.TrimSpace(os.Getenv("POSTGRES_SESSION_DB")),
		PostgresSSLMode:       strings.TrimSpace(os.Getenv("POSTGRES_SSL_MODE")),
		GRPCPort:              strings.TrimSpace(os.Getenv("SESSION_GRPC_PORT")),
		GRPCTLSCertFile:       strings.TrimSpace(os.Getenv("SESSION_TLS_CERT_FILE")),
		GRPCTLSKeyFile:        strings.TrimSpace(os.Getenv("SESSION_TLS_KEY_FILE")),
		IdentityURL:           strings.TrimSpace(os.Getenv("IDENTITY_GRPC_URL")),
		IdentityTLSCAFile:     strings.TrimSpace(os.Getenv("IDENTITY_TLS_CA_FILE")),
		IdentityTLSServerName: strings.TrimSpace(os.Getenv("IDENTITY_TLS_SERVER_NAME")),
		QuizBankURL:           strings.TrimSpace(os.Getenv("QUIZ_BANK_GRPC_URL")),
	}

	postgresPort, err := parsePort("POSTGRES_DB_PORT", env.PostgresPort)
	if err != nil {
		return Config{}, err
	}

	grpcPort, err := parsePort("SESSION_GRPC_PORT", env.GRPCPort)
	if err != nil {
		return Config{}, err
	}

	cfg := Config{
		Postgres: PostgresConfig{
			Host:     env.PostgresHost,
			Port:     postgresPort,
			User:     env.PostgresUser,
			Password: env.PostgresPassword,
			Database: env.PostgresDatabase,
			SSLMode:  env.PostgresSSLMode,
		},
		GRPC: GRPCConfig{
			Port:        grpcPort,
			TLSCertFile: env.GRPCTLSCertFile,
			TLSKeyFile:  env.GRPCTLSKeyFile,
		},
		Identity: IdentityConfig{
			URL:           env.IdentityURL,
			TLSCAFile:     env.IdentityTLSCAFile,
			TLSServerName: env.IdentityTLSServerName,
		},
		QuizBank: QuizBankConfig{
			URL: env.QuizBankURL,
		},
	}

	switch {
	case cfg.Postgres.Host == "":
		return Config{}, fmt.Errorf("missing required environment variable: POSTGRES_HOST")
	case cfg.Postgres.User == "":
		return Config{}, fmt.Errorf("missing required environment variable: POSTGRES_USER_SESSION")
	case cfg.Postgres.Password == "":
		return Config{}, fmt.Errorf("missing required environment variable: SESSION_DB_PASSWORD")
	case cfg.Postgres.Database == "":
		return Config{}, fmt.Errorf("missing required environment variable: POSTGRES_SESSION_DB")
	case cfg.Postgres.SSLMode == "":
		return Config{}, fmt.Errorf("missing required environment variable: POSTGRES_SSL_MODE")
	case cfg.GRPC.TLSCertFile == "":
		return Config{}, fmt.Errorf("missing required environment variable: SESSION_TLS_CERT_FILE")
	case cfg.GRPC.TLSKeyFile == "":
		return Config{}, fmt.Errorf("missing required environment variable: SESSION_TLS_KEY_FILE")
	case cfg.Identity.URL == "":
		return Config{}, fmt.Errorf("missing required environment variable: IDENTITY_GRPC_URL")
	case cfg.Identity.TLSCAFile == "":
		return Config{}, fmt.Errorf("missing required environment variable: IDENTITY_TLS_CA_FILE")
	case cfg.Identity.TLSServerName == "":
		return Config{}, fmt.Errorf("missing required environment variable: IDENTITY_TLS_SERVER_NAME")
	case cfg.QuizBank.URL == "":
		return Config{}, fmt.Errorf("missing required environment variable: QUIZ_BANK_GRPC_URL")
	}

	return cfg, nil
}

func parsePort(name, value string) (int, error) {
	if value == "" {
		return 0, fmt.Errorf("missing required environment variable: %s", name)
	}

	port, err := strconv.Atoi(value)
	if err != nil || port < 1 || port > 65535 {
		return 0, fmt.Errorf("invalid %s: %s", name, value)
	}

	return port, nil
}
