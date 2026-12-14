package session

import "testing"

func TestGeneratedJoinCodeHasLengthSix(t *testing.T) {
	code, err := GenerateJoinCode()
	if err != nil {
		t.Fatalf("generate join code: %v", err)
	}
	if len(code) != JoinCodeLength {
		t.Fatalf("expected length %d, got %q", JoinCodeLength, code)
	}
	if JoinCodeLength != 6 {
		t.Fatalf("join code length must stay 6, got %d", JoinCodeLength)
	}
}

func TestGeneratedJoinCodesAreNotSequential(t *testing.T) {
	seen := make(map[string]struct{}, 40)
	var previous string

	for i := 0; i < 40; i++ {
		code, err := GenerateJoinCode()
		if err != nil {
			t.Fatalf("generate join code: %v", err)
		}
		if _, exists := seen[code]; exists {
			t.Fatalf("generated the same join code twice in a short run: %s", code)
		}
		seen[code] = struct{}{}

		if previous != "" && nextSequentialCode(previous) == code {
			t.Fatalf("join codes look sequential: %s then %s", previous, code)
		}
		previous = code
	}
}

func nextSequentialCode(code string) string {
	digits := []byte(code)
	for i := len(digits) - 1; i >= 0; i-- {
		switch {
		case digits[i] == '9':
			digits[i] = '0'
		case digits[i] == 'Z':
			digits[i] = 'A'
		default:
			digits[i]++
			return string(digits)
		}
	}
	return string(digits)
}
