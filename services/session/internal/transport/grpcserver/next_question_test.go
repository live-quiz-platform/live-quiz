package grpcserver

import (
	"context"
	"testing"
	"time"

	identityv1 "github.com/live-quiz-platform/live-quiz/services/session/api/identity/v1"
	questionbankv1 "github.com/live-quiz-platform/live-quiz/services/session/api/question_bank/v1"
	quizv1 "github.com/live-quiz-platform/live-quiz/services/session/api/quiz/v1"
	sessionv1 "github.com/live-quiz-platform/live-quiz/services/session/api/session/v1"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestNextQuestionWhileOpenIsFailedPrecondition(t *testing.T) {
	client := startJoinClient(t, nil, nil)
	created := openStartedSession(t, client)

	ownerCtx, ownerCancel := context.WithTimeout(callerContext("prof-1", "professor"), 5*time.Second)
	defer ownerCancel()
	_, err := client.NextQuestion(ownerCtx, &sessionv1.NextQuestionRequest{SessionId: created.GetSessionId()})
	if status.Code(err) != codes.FailedPrecondition {
		t.Fatalf("next while open code = %v, want FailedPrecondition", status.Code(err))
	}

	got, err := client.GetSession(ownerCtx, &sessionv1.GetSessionRequest{SessionId: created.GetSessionId()})
	if err != nil {
		t.Fatalf("GetSession: %v", err)
	}
	if got.GetState() != sessionv1.SessionState_SESSION_STATE_QUESTION_OPEN {
		t.Fatalf("open question was skipped, state = %s", got.GetState())
	}
	if got.GetQuestion().GetPosition() != 1 {
		t.Fatalf("expected to stay on question 1, got %d", got.GetQuestion().GetPosition())
	}
}

func TestNextQuestionAfterCloseOpensFollowingQuestion(t *testing.T) {
	client := startTwoQuestionClient(t)
	created := openStartedSession(t, client)

	ownerCtx, ownerCancel := context.WithTimeout(callerContext("prof-1", "professor"), 5*time.Second)
	defer ownerCancel()
	if _, err := client.CloseQuestion(ownerCtx, &sessionv1.CloseQuestionRequest{SessionId: created.GetSessionId()}); err != nil {
		t.Fatalf("CloseQuestion: %v", err)
	}

	stream := watchUntilSnapshot(t, client, "student-1", "student", created.GetSessionId())
	before := time.Now()
	next, err := client.NextQuestion(ownerCtx, &sessionv1.NextQuestionRequest{SessionId: created.GetSessionId()})
	after := time.Now()
	if err != nil {
		t.Fatalf("NextQuestion: %v", err)
	}
	if next.GetState() != sessionv1.SessionState_SESSION_STATE_QUESTION_OPEN {
		t.Fatalf("expected question_open, got %s", next.GetState())
	}
	if next.GetCurrentQuestionPosition() != 2 {
		t.Fatalf("expected position 2, got %d", next.GetCurrentQuestionPosition())
	}

	got, err := client.GetSession(ownerCtx, &sessionv1.GetSessionRequest{SessionId: created.GetSessionId()})
	if err != nil {
		t.Fatalf("GetSession: %v", err)
	}
	if got.GetQuestion().GetPosition() != 2 || got.GetQuestion().GetText() != "What is 3+3?" {
		t.Fatalf("expected second public question, got position %d text %q", got.GetQuestion().GetPosition(), got.GetQuestion().GetText())
	}
	assertPublicQuestionSchema(t, got.GetQuestion())

	deadline := got.GetQuestion().GetDeadlineAt().AsTime()
	window := 20 * time.Second
	earliest := before.Add(window).Add(-2 * time.Second)
	latest := after.Add(window).Add(2 * time.Second)
	if deadline.Before(earliest) || deadline.After(latest) {
		t.Fatalf("deadline %s is outside the copied %s window [%s, %s]", deadline.UTC(), window, earliest.UTC(), latest.UTC())
	}

	event := recvQuestionOpened(t, stream, "student")
	if event.GetQuestion().GetPosition() != 2 {
		t.Fatalf("question_opened position = %d, want 2", event.GetQuestion().GetPosition())
	}
	assertPublicQuestionSchema(t, event.GetQuestion())
}

func TestNextQuestionOnLastClosedQuestionDoesNotFinish(t *testing.T) {
	client := startJoinClient(t, nil, nil)
	created := openStartedSession(t, client)

	ownerCtx, ownerCancel := context.WithTimeout(callerContext("prof-1", "professor"), 5*time.Second)
	defer ownerCancel()
	if _, err := client.CloseQuestion(ownerCtx, &sessionv1.CloseQuestionRequest{SessionId: created.GetSessionId()}); err != nil {
		t.Fatalf("CloseQuestion: %v", err)
	}

	_, err := client.NextQuestion(ownerCtx, &sessionv1.NextQuestionRequest{SessionId: created.GetSessionId()})
	if err != nil {
		t.Fatalf("NextQuestion on last closed question: %v", err)
	}

	got, err := client.GetSession(ownerCtx, &sessionv1.GetSessionRequest{SessionId: created.GetSessionId()})
	if err != nil {
		t.Fatalf("GetSession: %v", err)
	}
	if got.GetState() == sessionv1.SessionState_SESSION_STATE_FINISHED {
		t.Fatal("NextQuestion must not finish the session")
	}
	if got.GetState() != sessionv1.SessionState_SESSION_STATE_QUESTION_CLOSED {
		t.Fatalf("expected question_closed, got %s", got.GetState())
	}
}

func TestNextQuestionCannotReopenPreviousQuestion(t *testing.T) {
	client := startTwoQuestionClient(t)
	created := openStartedSession(t, client)

	ownerCtx, ownerCancel := context.WithTimeout(callerContext("prof-1", "professor"), 5*time.Second)
	defer ownerCancel()
	if _, err := client.CloseQuestion(ownerCtx, &sessionv1.CloseQuestionRequest{SessionId: created.GetSessionId()}); err != nil {
		t.Fatalf("close first question: %v", err)
	}
	if _, err := client.NextQuestion(ownerCtx, &sessionv1.NextQuestionRequest{SessionId: created.GetSessionId()}); err != nil {
		t.Fatalf("open second question: %v", err)
	}
	if _, err := client.CloseQuestion(ownerCtx, &sessionv1.CloseQuestionRequest{SessionId: created.GetSessionId()}); err != nil {
		t.Fatalf("close second question: %v", err)
	}

	if _, err := client.NextQuestion(ownerCtx, &sessionv1.NextQuestionRequest{SessionId: created.GetSessionId()}); err != nil {
		t.Fatalf("next after last question: %v", err)
	}

	got, err := client.GetSession(ownerCtx, &sessionv1.GetSessionRequest{SessionId: created.GetSessionId()})
	if err != nil {
		t.Fatalf("GetSession: %v", err)
	}
	if got.GetState() != sessionv1.SessionState_SESSION_STATE_QUESTION_CLOSED {
		t.Fatalf("expected to stay on the last closed question, got %s", got.GetState())
	}

	pool := openTestPool(t)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	var position int
	if err := pool.QueryRow(ctx, `SELECT current_question_position FROM sessions WHERE id = $1`, created.GetSessionId()).Scan(&position); err != nil {
		t.Fatalf("load current position: %v", err)
	}
	if position != 2 {
		t.Fatalf("expected current position to stay 2, got %d", position)
	}
}

func startTwoQuestionClient(t *testing.T) sessionv1.SessionServiceClient {
	t.Helper()
	client, _ := startSessionServerWithIdentity(t, &fakeIdentityServer{
		users: map[string]*identityv1.GetUserResponse{
			"prof-1":    professorUser(),
			"student-1": studentUser("student-1", true),
		},
	}, twoQuestionQuiz())
	return client
}

func twoQuestionQuiz() *quizv1.Quiz {
	quiz := sampleQuiz()
	quiz.Questions = append(quiz.Questions, &quizv1.QuizQuestion{
		Position:         2,
		SourceQuestionId: "q-2",
		Type:             questionbankv1.QuestionType_QUESTION_TYPE_SINGLE_CHOICE,
		Text:             "What is 3+3?",
		Options: []*questionbankv1.AnswerOption{
			{Id: "opt-c", Text: "6", IsCorrect: true},
			{Id: "opt-d", Text: "7", IsCorrect: false},
		},
	})
	return quiz
}
