package session

func scoreAnswer(question Question, optionIDs []string) float64 {
	correct := make(map[string]struct{}, len(question.Options))
	for _, option := range question.Options {
		if option.IsCorrect {
			correct[option.ID] = struct{}{}
		}
	}
	if len(correct) == 0 {
		return 0
	}

	selected := make(map[string]struct{}, len(optionIDs))
	matched := 0
	for _, optionID := range optionIDs {
		if _, seen := selected[optionID]; seen {
			continue
		}
		selected[optionID] = struct{}{}
		if _, ok := correct[optionID]; ok {
			matched++
		}
	}
	return float64(matched) / float64(len(correct))
}
