package session

import "time"

type PublicOption struct {
	ID   string
	Text string
}

type PublicQuestion struct {
	Position   int
	Text       string
	Type       string
	Options    []PublicOption
	DeadlineAt time.Time
}

func RemainingMs(item Session, now time.Time) int32 {
	if item.State != StateQuestionOpen || item.DeadlineAt == nil {
		return 0
	}
	remaining := item.DeadlineAt.UTC().Sub(now.UTC()).Milliseconds()
	if remaining < 0 {
		return 0
	}
	return int32(remaining)
}

func CurrentPublicQuestion(item Session) *PublicQuestion {
	if item.State != StateQuestionOpen || item.CurrentQuestionPosition == nil || item.DeadlineAt == nil {
		return nil
	}

	for _, question := range item.Questions {
		if question.Position != *item.CurrentQuestionPosition {
			continue
		}

		options := make([]PublicOption, 0, len(question.Options))
		for _, option := range question.Options {
			options = append(options, PublicOption{
				ID:   option.ID,
				Text: option.Text,
			})
		}

		return &PublicQuestion{
			Position:   question.Position,
			Text:       question.Text,
			Type:       question.Type,
			Options:    options,
			DeadlineAt: item.DeadlineAt.UTC(),
		}
	}

	return nil
}
