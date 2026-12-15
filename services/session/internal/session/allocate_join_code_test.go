package session

import (
	"context"
	"errors"
	"testing"
)

var errNoMoreJoinCodes = errors.New("no more join codes")

type scriptedJoinCodeSource struct {
	codes []string
	next  int
}

func (s *scriptedJoinCodeSource) Next() (string, error) {
	if s.next >= len(s.codes) {
		return "", errNoMoreJoinCodes
	}
	code := s.codes[s.next]
	s.next++
	return code, nil
}

type fakeJoinCodeStore struct {
	held map[string]string
}

func (s *fakeJoinCodeStore) JoinCodeHeld(_ context.Context, code string) (bool, error) {
	state, exists := s.held[code]
	if !exists {
		return false, nil
	}
	return state != StateFinished, nil
}

func TestAllocateJoinCodeRegeneratesOnCollision(t *testing.T) {
	store := &fakeJoinCodeStore{
		held: map[string]string{
			"AAAAAA": StateLobby,
		},
	}
	source := &scriptedJoinCodeSource{
		codes: []string{"AAAAAA", "BBBBBB"},
	}

	code, err := AllocateJoinCode(context.Background(), source, store)
	if err != nil {
		t.Fatalf("allocate join code: %v", err)
	}
	if code != "BBBBBB" {
		t.Fatalf("expected regenerated code BBBBBB, got %s", code)
	}
}

func TestAllocateJoinCodeNeverReturnsOpenSessionCode(t *testing.T) {
	store := &fakeJoinCodeStore{
		held: map[string]string{
			"OPEN22": StateQuestionOpen,
		},
	}
	source := &scriptedJoinCodeSource{
		codes: []string{"OPEN22", "OPEN22", "FREE33"},
	}

	code, err := AllocateJoinCode(context.Background(), source, store)
	if err != nil {
		t.Fatalf("allocate join code: %v", err)
	}
	if code == "OPEN22" {
		t.Fatal("returned a code still held by an open session")
	}
	if code != "FREE33" {
		t.Fatalf("expected FREE33 after collisions, got %s", code)
	}
}

func TestAllocateJoinCodeMayReuseCodeAfterFinish(t *testing.T) {
	store := &fakeJoinCodeStore{
		held: map[string]string{
			"DONE44": StateFinished,
		},
	}
	source := &scriptedJoinCodeSource{
		codes: []string{"DONE44"},
	}

	code, err := AllocateJoinCode(context.Background(), source, store)
	if err != nil {
		t.Fatalf("allocate join code: %v", err)
	}
	if code != "DONE44" {
		t.Fatalf("expected finished session code to be reusable, got %s", code)
	}
}
