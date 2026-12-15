package session

import "sync"

const (
	EventSnapshot          = "snapshot"
	EventStateChanged      = "state_changed"
	EventParticipantJoined = "participant_joined"
	EventQuestionOpened    = "question_opened"
	EventQuestionClosed    = "question_closed"
	EventSessionFinished   = "session_finished"
	EventAnswerProgress    = "answer_progress"
)

type Event struct {
	SessionID      string
	Type           string
	State          string
	JoinCode       string
	Participants   []Participant
	Question       *PublicQuestion
	Ranking        []RankingEntry
	AnsweredCount  int
	ConnectedCount int
}

type Participant struct {
	UserID      string
	DisplayName string
	Connected   bool
}

type RankingEntry struct {
	DisplayName string
	Score       float64
}

type Hub struct {
	mu          sync.Mutex
	subscribers map[string]map[chan Event]struct{}
}

func NewHub() *Hub {
	return &Hub{
		subscribers: make(map[string]map[chan Event]struct{}),
	}
}

func (h *Hub) Subscribe(sessionID string) (<-chan Event, func()) {
	channel := make(chan Event, 8)

	h.mu.Lock()
	if h.subscribers[sessionID] == nil {
		h.subscribers[sessionID] = make(map[chan Event]struct{})
	}
	h.subscribers[sessionID][channel] = struct{}{}
	h.mu.Unlock()

	unsubscribe := func() {
		h.mu.Lock()
		defer h.mu.Unlock()
		delete(h.subscribers[sessionID], channel)
		if len(h.subscribers[sessionID]) == 0 {
			delete(h.subscribers, sessionID)
		}
	}

	return channel, unsubscribe
}

func (h *Hub) Publish(event Event) {
	h.mu.Lock()
	defer h.mu.Unlock()

	for channel := range h.subscribers[event.SessionID] {
		select {
		case channel <- event:
		default:
		}
	}
}
