package session

import (
	"strings"
	"time"
)

const (
	StateLobby          = "lobby"
	StateQuestionOpen   = "question_open"
	StateQuestionClosed = "question_closed"
	StateFinished       = "finished"
)

type Session struct {
	ID                      string
	OwnerID                 string
	SourceQuizID            string
	Title                   string
	JoinCode                string
	State                   string
	TimePerQuestionSeconds  int
	SpeedBonusEnabled       bool
	CurrentQuestionPosition *int
	DeadlineAt              *time.Time
	CreatedAt               time.Time
	Questions               []Question
}

type Question struct {
	ID               string
	Position         int
	SourceQuestionID string
	Type             string
	Text             string
	Options          []Option
}

type Answer struct {
	SessionID        string
	QuestionPosition int
	UserID           string
	OptionIDs        []string
	Score            float64
	Confidence       string
}

const (
	ConfidenceSigur   = "SIGUR"
	ConfidenceNesigur = "NESIGUR"
	ConfidenceGhicesc = "GHICESC"
)

func NormalizeConfidence(confidence string) (string, error) {
	confidence = strings.ToUpper(strings.TrimSpace(confidence))
	if confidence == "" || confidence == "UNSPECIFIED" {
		return ConfidenceNesigur, nil
	}
	switch confidence {
	case ConfidenceSigur, ConfidenceNesigur, ConfidenceGhicesc:
		return confidence, nil
	default:
		return "", ErrInvalidConfidence
	}
}

type Option struct {
	ID             string
	SourceOptionID string
	Position       int
	Text           string
	IsCorrect      bool
}
