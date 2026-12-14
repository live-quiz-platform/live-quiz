package session

import (
	"context"
	"crypto/rand"
	"fmt"
)

const (
	JoinCodeLength   = 6
	JoinCodeAlphabet = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789"
	joinCodeAttempts = 32
)

type JoinCodeSource interface {
	Next() (string, error)
}

type JoinCodeStore interface {
	JoinCodeHeld(ctx context.Context, code string) (bool, error)
}

func GenerateJoinCode() (string, error) {
	alphabet := []byte(JoinCodeAlphabet)
	code := make([]byte, JoinCodeLength)
	random := make([]byte, JoinCodeLength)

	if _, err := rand.Read(random); err != nil {
		return "", fmt.Errorf("generate join code: %w", err)
	}

	for i := range code {
		code[i] = alphabet[int(random[i])%len(alphabet)]
	}

	return string(code), nil
}

func AllocateJoinCode(
	ctx context.Context,
	source JoinCodeSource,
	store JoinCodeStore,
) (string, error) {
	if source == nil {
		return "", fmt.Errorf("join code source is required")
	}
	if store == nil {
		return "", fmt.Errorf("join code store is required")
	}

	for attempt := 0; attempt < joinCodeAttempts; attempt++ {
		if err := ctx.Err(); err != nil {
			return "", err
		}

		code, err := source.Next()
		if err != nil {
			return "", err
		}

		held, err := store.JoinCodeHeld(ctx, code)
		if err != nil {
			return "", fmt.Errorf("check join code: %w", err)
		}
		if !held {
			return code, nil
		}
	}

	return "", fmt.Errorf("could not allocate a free join code")
}
