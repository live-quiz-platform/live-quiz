package session

import (
	"strings"
	"testing"
	"unicode"
)

func TestGeneratedJoinCodeNeverUsesForbiddenCharacters(t *testing.T) {
	forbidden := []rune{'0', 'O', '1', 'I'}

	for i := 0; i < 300; i++ {
		code, err := GenerateJoinCode()
		if err != nil {
			t.Fatalf("generate join code: %v", err)
		}

		for _, char := range code {
			for _, banned := range forbidden {
				if char == banned {
					t.Fatalf("generated %q contains forbidden character %q", code, string(banned))
				}
			}
			if !strings.ContainsRune(JoinCodeAlphabet, char) {
				t.Fatalf("generated %q uses character %q outside the alphabet", code, string(char))
			}
			if unicode.IsLower(char) {
				t.Fatalf("generated %q uses lowercase character %q", code, string(char))
			}
		}
	}
}

func TestJoinCodeAlphabetExcludesAmbiguousCharacters(t *testing.T) {
	if JoinCodeAlphabet == "" {
		t.Fatal("join code alphabet is empty")
	}

	for _, banned := range []rune{'0', 'O', '1', 'I'} {
		if strings.ContainsRune(JoinCodeAlphabet, banned) {
			t.Fatalf("alphabet still contains %q: %s", string(banned), JoinCodeAlphabet)
		}
	}

	seen := make(map[rune]struct{}, len(JoinCodeAlphabet))
	for _, char := range JoinCodeAlphabet {
		if _, exists := seen[char]; exists {
			t.Fatalf("alphabet has duplicate character %q", string(char))
		}
		seen[char] = struct{}{}
	}
}
