package grpcserver

import (
	"context"
	"strings"
	"time"

	sessionv1 "github.com/live-quiz-platform/live-quiz/services/session/api/session/v1"
	"github.com/live-quiz-platform/live-quiz/services/session/internal/session"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type Server struct {
	sessionv1.UnimplementedSessionServiceServer
	users   session.UserLookup
	quizzes session.QuizSource
	store   session.SessionStore
	hub     *session.Hub
}

func NewServer(
	users session.UserLookup,
	quizzes session.QuizSource,
	store session.SessionStore,
) *Server {
	return &Server{
		users:   users,
		quizzes: quizzes,
		store:   store,
		hub:     session.NewHub(),
	}
}

func (s *Server) PublishSessionEvent(event session.Event) {
	if s.hub == nil {
		return
	}
	s.hub.Publish(event)
}

func StreamIdentityInterceptor(
	srv any,
	ss grpc.ServerStream,
	info *grpc.StreamServerInfo,
	handler grpc.StreamHandler,
) error {
	if strings.HasPrefix(info.FullMethod, "/grpc.health.v1.") {
		return handler(srv, ss)
	}

	userID, role := callerFromContext(ss.Context())
	if userID == "" || role == "" {
		return status.Error(codes.PermissionDenied, "missing caller identity")
	}

	return handler(srv, ss)
}

// WatchSession allows the owner professor and a joined participant to subscribe.
func (s *Server) WatchSession(
	req *sessionv1.WatchSessionRequest,
	stream sessionv1.SessionService_WatchSessionServer,
) error {
	userID, role := callerFromContext(stream.Context())
	item, err := session.SessionForWatch(stream.Context(), s.store, userID, role, req.GetSessionId())
	if err != nil {
		return err
	}

	participants, err := s.store.ListParticipants(stream.Context(), item.ID)
	if err != nil {
		return err
	}

	var ranking []session.RankingEntry
	if item.State == session.StateFinished {
		ranking, err = s.store.ListRanking(stream.Context(), item.ID)
		if err != nil {
			return err
		}
	}

	if err := stream.Send(sessionEvent(session.Event{
		SessionID:    item.ID,
		Type:         session.EventSnapshot,
		State:        item.State,
		JoinCode:     item.JoinCode,
		Participants: participants,
		Question:     session.CurrentPublicQuestion(item),
		Ranking:      ranking,
	})); err != nil {
		return err
	}

	if item.State == session.StateFinished {
		return nil
	}

	events, unsubscribe := s.hub.Subscribe(item.ID)
	defer unsubscribe()

	for {
		select {
		case <-stream.Context().Done():
			return stream.Context().Err()
		case event := <-events:
			if event.Type == session.EventAnswerProgress && role != session.RoleProfessor {
				continue
			}
			if err := stream.Send(sessionEvent(event)); err != nil {
				return err
			}
		}
	}
}

func sessionParticipants(participants []session.Participant) []*sessionv1.Participant {
	mapped := make([]*sessionv1.Participant, 0, len(participants))
	for _, participant := range participants {
		mapped = append(mapped, &sessionv1.Participant{
			UserId:      participant.UserID,
			DisplayName: participant.DisplayName,
			Connected:   participant.Connected,
		})
	}
	return mapped
}

func sessionEvent(event session.Event) *sessionv1.SessionEvent {
	eventType := sessionv1.SessionEventType_SESSION_EVENT_TYPE_UNSPECIFIED
	switch event.Type {
	case session.EventSnapshot:
		eventType = sessionv1.SessionEventType_SESSION_EVENT_TYPE_SNAPSHOT
	case session.EventStateChanged:
		eventType = sessionv1.SessionEventType_SESSION_EVENT_TYPE_STATE_CHANGED
	case session.EventParticipantJoined:
		eventType = sessionv1.SessionEventType_SESSION_EVENT_TYPE_PARTICIPANT_JOINED
	case session.EventQuestionOpened:
		eventType = sessionv1.SessionEventType_SESSION_EVENT_TYPE_QUESTION_OPENED
	case session.EventQuestionClosed:
		eventType = sessionv1.SessionEventType_SESSION_EVENT_TYPE_QUESTION_CLOSED
	case session.EventSessionFinished:
		eventType = sessionv1.SessionEventType_SESSION_EVENT_TYPE_SESSION_FINISHED
	case session.EventAnswerProgress:
		eventType = sessionv1.SessionEventType_SESSION_EVENT_TYPE_ANSWER_PROGRESS
	}

	payload := &sessionv1.SessionEvent{
		SessionId:    event.SessionID,
		Type:         eventType,
		State:        sessionState(event.State),
		JoinCode:     event.JoinCode,
		Participants: sessionParticipants(event.Participants),
		Question:     liveQuestion(event.Question),
		Ranking:      sessionRanking(event.Ranking),
	}
	if event.Type == session.EventAnswerProgress {
		payload.AnswerProgress = &sessionv1.AnswerProgress{
			AnsweredCount:  int32(event.AnsweredCount),
			ConnectedCount: int32(event.ConnectedCount),
		}
	}
	return payload
}

func sessionRanking(ranking []session.RankingEntry) []*sessionv1.RankingEntry {
	mapped := make([]*sessionv1.RankingEntry, 0, len(ranking))
	for _, entry := range ranking {
		mapped = append(mapped, &sessionv1.RankingEntry{
			DisplayName: entry.DisplayName,
			Score:       entry.Score,
		})
	}
	return mapped
}

func liveQuestion(question *session.PublicQuestion) *sessionv1.LiveQuestion {
	if question == nil {
		return nil
	}

	options := make([]*sessionv1.LiveOption, 0, len(question.Options))
	for _, option := range question.Options {
		options = append(options, &sessionv1.LiveOption{
			Id:   option.ID,
			Text: option.Text,
		})
	}

	return &sessionv1.LiveQuestion{
		Position:   int32(question.Position),
		Text:       question.Text,
		Type:       question.Type,
		Options:    options,
		DeadlineAt: timestamppb.New(question.DeadlineAt),
	}
}

func IdentityInterceptor(
	ctx context.Context,
	req any,
	info *grpc.UnaryServerInfo,
	handler grpc.UnaryHandler,
) (any, error) {
	if strings.HasPrefix(info.FullMethod, "/grpc.health.v1.") {
		return handler(ctx, req)
	}

	userID, role := callerFromContext(ctx)
	if userID == "" || role == "" {
		return nil, status.Error(codes.PermissionDenied, "missing caller identity")
	}

	return handler(ctx, req)
}

func (s *Server) CreateSession(
	ctx context.Context,
	req *sessionv1.CreateSessionRequest,
) (*sessionv1.CreateSessionResponse, error) {
	userID, role := callerFromContext(ctx)
	item, err := session.CreateSession(
		ctx,
		s.users,
		s.quizzes,
		s.store,
		userID,
		role,
		req.GetQuizId(),
	)
	if err != nil {
		return nil, err
	}

	return &sessionv1.CreateSessionResponse{
		SessionId: item.ID,
		JoinCode:  item.JoinCode,
		State:     sessionState(item.State),
	}, nil
}

func (s *Server) CloseQuestion(
	ctx context.Context,
	req *sessionv1.CloseQuestionRequest,
) (*sessionv1.CloseQuestionResponse, error) {
	userID, role := callerFromContext(ctx)
	item, err := session.CloseQuestion(ctx, s.store, userID, role, req.GetSessionId())
	if err != nil {
		return nil, err
	}

	s.PublishSessionEvent(session.Event{
		SessionID: item.ID,
		Type:      session.EventQuestionClosed,
		State:     item.State,
		JoinCode:  item.JoinCode,
	})

	return &sessionv1.CloseQuestionResponse{
		SessionId: item.ID,
		State:     sessionState(item.State),
	}, nil
}

func (s *Server) NextQuestion(
	ctx context.Context,
	req *sessionv1.NextQuestionRequest,
) (*sessionv1.NextQuestionResponse, error) {
	userID, role := callerFromContext(ctx)
	item, err := session.NextQuestion(ctx, s.store, userID, role, req.GetSessionId(), time.Now().UTC())
	if err != nil {
		return nil, err
	}

	if item.State == session.StateQuestionOpen {
		s.PublishSessionEvent(session.Event{
			SessionID: item.ID,
			Type:      session.EventQuestionOpened,
			State:     item.State,
			JoinCode:  item.JoinCode,
			Question:  session.CurrentPublicQuestion(item),
		})
	}

	position := int32(0)
	if item.CurrentQuestionPosition != nil {
		position = int32(*item.CurrentQuestionPosition)
	}

	return &sessionv1.NextQuestionResponse{
		SessionId:               item.ID,
		State:                   sessionState(item.State),
		CurrentQuestionPosition: position,
	}, nil
}

func (s *Server) FinishSession(
	ctx context.Context,
	req *sessionv1.FinishSessionRequest,
) (*sessionv1.FinishSessionResponse, error) {
	userID, role := callerFromContext(ctx)
	item, err := session.FinishSession(ctx, s.store, userID, role, req.GetSessionId())
	if err != nil {
		return nil, err
	}

	ranking, err := s.store.ListRanking(ctx, item.ID)
	if err != nil {
		return nil, err
	}

	s.PublishSessionEvent(session.Event{
		SessionID: item.ID,
		Type:      session.EventSessionFinished,
		State:     item.State,
		JoinCode:  item.JoinCode,
		Ranking:   ranking,
	})

	return &sessionv1.FinishSessionResponse{
		SessionId: item.ID,
		State:     sessionState(item.State),
	}, nil
}

func (s *Server) SubmitAnswer(
	ctx context.Context,
	req *sessionv1.SubmitAnswerRequest,
) (*sessionv1.SubmitAnswerResponse, error) {
	userID, role := callerFromContext(ctx)
	if err := session.SubmitAnswer(ctx, s.store, userID, role, req.GetSessionId(), req.GetOptionIds(), time.Now().UTC()); err != nil {
		return nil, err
	}

	item, err := s.store.GetByID(ctx, req.GetSessionId())
	if err != nil {
		return nil, err
	}
	if err := s.publishAnswerProgress(ctx, item); err != nil {
		return nil, err
	}

	return &sessionv1.SubmitAnswerResponse{Accepted: true}, nil
}

func (s *Server) publishAnswerProgress(ctx context.Context, item session.Session) error {
	answeredCount := 0
	if item.CurrentQuestionPosition != nil {
		count, err := s.store.CountAnswersForQuestion(ctx, item.ID, *item.CurrentQuestionPosition)
		if err != nil {
			return err
		}
		answeredCount = count
	}

	connectedCount, err := s.store.CountConnectedParticipants(ctx, item.ID)
	if err != nil {
		return err
	}

	s.PublishSessionEvent(session.Event{
		SessionID:      item.ID,
		Type:           session.EventAnswerProgress,
		State:          item.State,
		JoinCode:       item.JoinCode,
		AnsweredCount:  answeredCount,
		ConnectedCount: connectedCount,
	})
	return nil
}

func (s *Server) RunDeadlineClock(ctx context.Context) {
	ticker := time.NewTicker(50 * time.Millisecond)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			s.closeDueQuestions(ctx)
		}
	}
}

func (s *Server) closeDueQuestions(ctx context.Context) {
	closed, err := session.CloseDueQuestions(ctx, s.store, time.Now().UTC())
	if err != nil {
		return
	}
	for _, item := range closed {
		s.PublishSessionEvent(session.Event{
			SessionID: item.ID,
			Type:      session.EventQuestionClosed,
			State:     item.State,
			JoinCode:  item.JoinCode,
		})
	}
}

func (s *Server) StartSession(
	ctx context.Context,
	req *sessionv1.StartSessionRequest,
) (*sessionv1.StartSessionResponse, error) {
	userID, role := callerFromContext(ctx)
	item, err := session.StartSession(ctx, s.store, userID, role, req.GetSessionId())
	if err != nil {
		return nil, err
	}

	s.PublishSessionEvent(session.Event{
		SessionID: item.ID,
		Type:      session.EventQuestionOpened,
		State:     item.State,
		JoinCode:  item.JoinCode,
		Question:  session.CurrentPublicQuestion(item),
	})

	position := int32(0)
	if item.CurrentQuestionPosition != nil {
		position = int32(*item.CurrentQuestionPosition)
	}

	return &sessionv1.StartSessionResponse{
		SessionId:               item.ID,
		State:                   sessionState(item.State),
		CurrentQuestionPosition: position,
	}, nil
}

func (s *Server) JoinSession(
	ctx context.Context,
	req *sessionv1.JoinSessionRequest,
) (*sessionv1.JoinSessionResponse, error) {
	userID, role := callerFromContext(ctx)
	item, participant, err := session.JoinSession(ctx, s.users, s.store, userID, role, req.GetCode())
	if err != nil {
		return nil, err
	}

	s.PublishSessionEvent(session.Event{
		SessionID:    item.ID,
		Type:         session.EventParticipantJoined,
		State:        item.State,
		JoinCode:     item.JoinCode,
		Participants: []session.Participant{participant},
	})

	if err := s.publishAnswerProgress(ctx, item); err != nil {
		return nil, err
	}

	return &sessionv1.JoinSessionResponse{
		SessionId: item.ID,
		State:     sessionState(item.State),
	}, nil
}

func (s *Server) SetPresence(
	ctx context.Context,
	req *sessionv1.SetPresenceRequest,
) (*sessionv1.SetPresenceResponse, error) {
	userID, role := callerFromContext(ctx)
	item, changed, err := session.SetPresence(
		ctx,
		s.store,
		userID,
		role,
		req.GetSessionId(),
		req.GetConnected(),
	)
	if err != nil {
		return nil, err
	}
	if changed {
		if err := s.publishAnswerProgress(ctx, item); err != nil {
			return nil, err
		}
	}
	return &sessionv1.SetPresenceResponse{}, nil
}

func (s *Server) GetSession(
	ctx context.Context,
	req *sessionv1.GetSessionRequest,
) (*sessionv1.GetSessionResponse, error) {
	userID, role := callerFromContext(ctx)
	item, err := session.GetSession(ctx, s.store, userID, role, req.GetSessionId())
	if err != nil {
		return nil, err
	}

	participants, err := s.store.ListParticipants(ctx, item.ID)
	if err != nil {
		return nil, err
	}

	var ranking []session.RankingEntry
	if item.State == session.StateFinished {
		ranking, err = s.store.ListRanking(ctx, item.ID)
		if err != nil {
			return nil, err
		}
	}

	alreadyAnswered := false
	var optionIDs []string
	if role == session.RoleStudent && item.CurrentQuestionPosition != nil {
		ids, found, err := s.store.GetAnswerOptionIDs(ctx, item.ID, userID, *item.CurrentQuestionPosition)
		if err != nil {
			return nil, err
		}
		if found {
			alreadyAnswered = true
			optionIDs = ids
		}
	}

	return &sessionv1.GetSessionResponse{
		SessionId:       item.ID,
		JoinCode:        item.JoinCode,
		State:           sessionState(item.State),
		Participants:    sessionParticipants(participants),
		Question:        liveQuestion(session.CurrentPublicQuestion(item)),
		Ranking:         sessionRanking(ranking),
		RemainingMs:     session.RemainingMs(item, time.Now().UTC()),
		AlreadyAnswered: alreadyAnswered,
		OptionIds:       optionIDs,
	}, nil
}

func callerFromContext(ctx context.Context) (string, string) {
	md, ok := metadata.FromIncomingContext(ctx)
	if !ok {
		return "", ""
	}

	return firstMetadata(md, "x-user-id"), firstMetadata(md, "x-user-role")
}

func firstMetadata(md metadata.MD, key string) string {
	values := md.Get(key)
	if len(values) == 0 {
		return ""
	}
	return strings.TrimSpace(values[0])
}

func sessionState(state string) sessionv1.SessionState {
	switch state {
	case session.StateLobby:
		return sessionv1.SessionState_SESSION_STATE_LOBBY
	case session.StateQuestionOpen:
		return sessionv1.SessionState_SESSION_STATE_QUESTION_OPEN
	case session.StateQuestionClosed:
		return sessionv1.SessionState_SESSION_STATE_QUESTION_CLOSED
	case session.StateFinished:
		return sessionv1.SessionState_SESSION_STATE_FINISHED
	default:
		return sessionv1.SessionState_SESSION_STATE_UNSPECIFIED
	}
}
