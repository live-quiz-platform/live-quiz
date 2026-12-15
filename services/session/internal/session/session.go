package session

import "time"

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
	AnswerTimeMs     int64
}

type Option struct {
	ID             string
	SourceOptionID string
	Position       int
	Text           string
	IsCorrect      bool
}
