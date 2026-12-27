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

	events, unsubscribe := s.hub.Subscribe(item.ID)
	defer unsubscribe()

	participants, err := s.store.ListParticipants(stream.Context(), item.ID)
	if err != nil {
		return err
	}

	if err := stream.Send(sessionEvent(session.Event{
		SessionID:    item.ID,
		Type:         session.EventSnapshot,
		State:        item.State,
		JoinCode:     item.JoinCode,
		Participants: participants,
		Question:     session.CurrentPublicQuestion(item),
	})); err != nil {
		return err
	}

	for {
		select {
		case <-stream.Context().Done():
			return stream.Context().Err()
		case event := <-events:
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
	}

	return &sessionv1.SessionEvent{
		SessionId:    event.SessionID,
		Type:         eventType,
		State:        sessionState(event.State),
		JoinCode:     event.JoinCode,
		Participants: sessionParticipants(event.Participants),
		Question:     liveQuestion(event.Question),
	}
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

	s.PublishSessionEvent(session.Event{
		SessionID: item.ID,
		Type:      session.EventSessionFinished,
		State:     item.State,
		JoinCode:  item.JoinCode,
	})

	return &sessionv1.FinishSessionResponse{
		SessionId: item.ID,
		State:     sessionState(item.State),
	}, nil
}

func (s *Server) ScheduleSession(
	ctx context.Context,
	req *sessionv1.ScheduleSessionRequest,
) (*sessionv1.ScheduleSessionResponse, error) {
	userID, role := callerFromContext(ctx)
	scheduledAt := time.Time{}
	if req.GetScheduledAt() != nil {
		scheduledAt = req.GetScheduledAt().AsTime()
	}
	item, err := session.ScheduleSession(
		ctx,
		s.users,
		s.quizzes,
		s.store,
		userID,
		role,
		req.GetQuizId(),
		req.GetCourseId(),
		scheduledAt,
		time.Now().UTC(),
	)
	if err != nil {
		return nil, err
	}
	return &sessionv1.ScheduleSessionResponse{
		SessionId: item.ID,
		State:     sessionState(item.State),
	}, nil
}

func (s *Server) OpenLobby(
	ctx context.Context,
	req *sessionv1.OpenLobbyRequest,
) (*sessionv1.OpenLobbyResponse, error) {
	userID, role := callerFromContext(ctx)
	item, err := session.OpenLobby(ctx, s.store, userID, role, req.GetSessionId())
	if err != nil {
		return nil, err
	}
	return &sessionv1.OpenLobbyResponse{
		SessionId: item.ID,
		JoinCode:  item.JoinCode,
		State:     sessionState(item.State),
	}, nil
}

func (s *Server) ListScheduledSessions(
	ctx context.Context,
	req *sessionv1.ListScheduledSessionsRequest,
) (*sessionv1.ListScheduledSessionsResponse, error) {
	userID, role := callerFromContext(ctx)
	items, err := session.ListScheduledSessions(ctx, s.store, userID, role, req.GetCourseId())
	if err != nil {
		return nil, err
	}
	out := &sessionv1.ListScheduledSessionsResponse{
		Sessions: make([]*sessionv1.ScheduledSession, 0, len(items)),
	}
	for _, item := range items {
		entry := &sessionv1.ScheduledSession{
			SessionId: item.ID,
			QuizId:    item.SourceQuizID,
			CourseId:  item.CourseID,
			Title:     item.Title,
		}
		if item.ScheduledAt != nil {
			entry.ScheduledAt = timestamppb.New(*item.ScheduledAt)
		}
		out.Sessions = append(out.Sessions, entry)
	}
	return out, nil
}

func (s *Server) SubmitAnswer(
	ctx context.Context,
	req *sessionv1.SubmitAnswerRequest,
) (*sessionv1.SubmitAnswerResponse, error) {
	userID, role := callerFromContext(ctx)
	if err := session.SubmitAnswer(ctx, s.store, userID, role, req.GetSessionId(), req.GetOptionIds(), time.Now().UTC()); err != nil {
		return nil, err
	}
	return &sessionv1.SubmitAnswerResponse{Accepted: true}, nil
}

func (s *Server) GetLeaderboard(
	ctx context.Context,
	req *sessionv1.GetLeaderboardRequest,
) (*sessionv1.GetLeaderboardResponse, error) {
	userID, _ := callerFromContext(ctx)
	leaderboard, err := session.GetLeaderboard(ctx, s.store, userID, req.GetSessionId())
	if err != nil {
		return nil, err
	}

	top := make([]*sessionv1.LeaderboardEntry, 0, len(leaderboard.Top))
	for _, entry := range leaderboard.Top {
		top = append(top, &sessionv1.LeaderboardEntry{
			Rank:                   int32(entry.Rank),
			UserId:                 entry.UserID,
			DisplayName:            entry.DisplayName,
			Score:                  entry.Score,
			CumulativeAnswerTimeMs: entry.CumulativeAnswerTimeMs,
		})
	}

	var currentUser *sessionv1.LeaderboardEntry
	if leaderboard.CurrentUser != nil {
		currentUser = &sessionv1.LeaderboardEntry{
			Rank:                   int32(leaderboard.CurrentUser.Rank),
			UserId:                 leaderboard.CurrentUser.UserID,
			DisplayName:            leaderboard.CurrentUser.DisplayName,
			Score:                  leaderboard.CurrentUser.Score,
			CumulativeAnswerTimeMs: leaderboard.CurrentUser.CumulativeAnswerTimeMs,
		}
	}

	return &sessionv1.GetLeaderboardResponse{
		Top:             top,
		CurrentPosition: int32(leaderboard.CurrentPosition),
		CurrentUser:     currentUser,
	}, nil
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

	return &sessionv1.JoinSessionResponse{
		SessionId: item.ID,
		State:     sessionState(item.State),
	}, nil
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

	return &sessionv1.GetSessionResponse{
		SessionId:    item.ID,
		JoinCode:     item.JoinCode,
		State:        sessionState(item.State),
		Participants: sessionParticipants(participants),
		Question:     liveQuestion(session.CurrentPublicQuestion(item)),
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
	case session.StateScheduled:
		return sessionv1.SessionState_SESSION_STATE_SCHEDULED
	default:
		return sessionv1.SessionState_SESSION_STATE_UNSPECIFIED
	}
}
