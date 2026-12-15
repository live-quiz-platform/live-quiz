package session

import (
	"testing"
)

func TestNormalizeConfidence(t *testing.T) {
	tests := []struct {
		name       string
		confidence string
		want       string
		wantErr    bool
	}{
		{name: "empty defaults to unsure", confidence: "", want: ConfidenceNesigur},
		{name: "unspecified defaults to unsure", confidence: "UNSPECIFIED", want: ConfidenceNesigur},
		{name: "sure", confidence: "SIGUR", want: ConfidenceSigur},
		{name: "unsure", confidence: "NESIGUR", want: ConfidenceNesigur},
		{name: "guessing", confidence: "GHICESC", want: ConfidenceGhicesc},
		{name: "lowercase is normalized", confidence: "sigur", want: ConfidenceSigur},
		{name: "unknown is invalid", confidence: "ALTUL", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := NormalizeConfidence(tt.confidence)
			if tt.wantErr {
				if err != ErrInvalidConfidence {
					t.Fatalf("NormalizeConfidence() error = %v, want ErrInvalidConfidence", err)
				}
				return
			}
			if err != nil {
				t.Fatalf("NormalizeConfidence() unexpected error = %v", err)
			}
			if got != tt.want {
				t.Fatalf("NormalizeConfidence() = %q, want %q", got, tt.want)
			}
		})
	}
}
