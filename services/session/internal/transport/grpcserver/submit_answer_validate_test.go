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
	"google.golang.org/protobuf/reflect/protoreflect"
)

func TestSubmitAnswerUnknownOptionIsFailedPrecondition(t *testing.T) {
	client := startJoinClient(t, nil, nil)
	created := openStartedSession(t, client)

	ctx, cancel := context.WithTimeout(callerContext("student-1", "student"), 5*time.Second)
	defer cancel()
	_, err := client.SubmitAnswer(ctx, &sessionv1.SubmitAnswerRequest{
		SessionId: created.GetSessionId(),
		OptionIds: []string{"00000000-0000-0000-0000-000000000001"},
	})
	if status.Code(err) != codes.FailedPrecondition {
		t.Fatalf("unknown option code = %v, want FailedPrecondition", status.Code(err))
	}
	assertNoSavedAnswer(t, created.GetSessionId(), "student-1")
}

func TestSubmitAnswerSingleChoiceRejectsTwoOptions(t *testing.T) {
	client := startJoinClient(t, nil, nil)
	created := openStartedSession(t, client)
	optionIDs := currentOptionIDs(t, client, created.GetSessionId())
	if len(optionIDs) < 2 {
		t.Fatalf("expected two single-choice options, got %d", len(optionIDs))
	}

	ctx, cancel := context.WithTimeout(callerContext("student-1", "student"), 5*time.Second)
	defer cancel()
	_, err := client.SubmitAnswer(ctx, &sessionv1.SubmitAnswerRequest{
		SessionId: created.GetSessionId(),
		OptionIds: optionIDs[:2],
	})
	if status.Code(err) != codes.FailedPrecondition {
		t.Fatalf("single choice with two options code = %v, want FailedPrecondition", status.Code(err))
	}
	assertNoSavedAnswer(t, created.GetSessionId(), "student-1")
}

func TestSubmitAnswerMultipleChoiceRejectsZeroOptions(t *testing.T) {
	client := startQuizClient(t, multipleChoiceQuiz())
	created := openStartedSession(t, client)

	ctx, cancel := context.WithTimeout(callerContext("student-1", "student"), 5*time.Second)
	defer cancel()
	_, err := client.SubmitAnswer(ctx, &sessionv1.SubmitAnswerRequest{
		SessionId: created.GetSessionId(),
		OptionIds: nil,
	})
	if status.Code(err) != codes.FailedPrecondition {
		t.Fatalf("multiple choice with zero options code = %v, want FailedPrecondition", status.Code(err))
	}
	assertNoSavedAnswer(t, created.GetSessionId(), "student-1")
}

func TestSubmitAnswerSuccessReturnsAcceptedWithoutScore(t *testing.T) {
	client := startJoinClient(t, nil, nil)
	created := openStartedSession(t, client)
	optionID := currentOptionIDs(t, client, created.GetSessionId())[0]

	ctx, cancel := context.WithTimeout(callerContext("student-1", "student"), 5*time.Second)
	defer cancel()
	got, err := client.SubmitAnswer(ctx, &sessionv1.SubmitAnswerRequest{
		SessionId: created.GetSessionId(),
		OptionIds: []string{optionID},
	})
	if err != nil {
		t.Fatalf("SubmitAnswer: %v", err)
	}
	if !got.GetAccepted() {
		t.Fatal("expected accepted=true")
	}
	assertFieldsOnly(t, got.ProtoReflect().Descriptor(), "accepted")
	assertNoScoreFields(t, got.ProtoReflect().Descriptor())
	assertSavedAnswer(t, created.GetSessionId(), "student-1", optionID)
}

func assertNoScoreFields(t *testing.T, descriptor protoreflect.MessageDescriptor) {
	t.Helper()
	fields := descriptor.Fields()
	for i := 0; i < fields.Len(); i++ {
		name := string(fields.Get(i).Name())
		switch name {
		case "score", "is_correct", "correct", "correctness":
			t.Fatalf("SubmitAnswerResponse must not expose %s", name)
		}
	}
}

func TestSubmitAnswerConfidenceDefaultsToNesigurAndAcceptsKnownValues(t *testing.T) {
	for _, tc := range []struct {
		name       string
		confidence sessionv1.ConfidenceLevel
		want       string
	}{
		{name: "unspecified defaults", confidence: sessionv1.ConfidenceLevel_CONFIDENCE_LEVEL_UNSPECIFIED, want: "NESIGUR"},
		{name: "sure", confidence: sessionv1.ConfidenceLevel_CONFIDENCE_LEVEL_SIGUR, want: "SIGUR"},
		{name: "unsure", confidence: sessionv1.ConfidenceLevel_CONFIDENCE_LEVEL_NESIGUR, want: "NESIGUR"},
		{name: "guessing", confidence: sessionv1.ConfidenceLevel_CONFIDENCE_LEVEL_GHICESC, want: "GHICESC"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			client := startJoinClient(t, nil, nil)
			created := openStartedSession(t, client)
			optionID := currentOptionIDs(t, client, created.GetSessionId())[0]

			ctx, cancel := context.WithTimeout(callerContext("student-1", "student"), 5*time.Second)
			defer cancel()
			_, err := client.SubmitAnswer(ctx, &sessionv1.SubmitAnswerRequest{
				SessionId:  created.GetSessionId(),
				OptionIds:  []string{optionID},
				Confidence: tc.confidence,
			})
			if err != nil {
				t.Fatalf("SubmitAnswer: %v", err)
			}
			assertSavedConfidence(t, created.GetSessionId(), "student-1", tc.want)
		})
	}
}

func TestSubmitAnswerUnknownConfidenceIsInvalid(t *testing.T) {
	client := startJoinClient(t, nil, nil)
	created := openStartedSession(t, client)
	optionID := currentOptionIDs(t, client, created.GetSessionId())[0]

	ctx, cancel := context.WithTimeout(callerContext("student-1", "student"), 5*time.Second)
	defer cancel()
	_, err := client.SubmitAnswer(ctx, &sessionv1.SubmitAnswerRequest{
		SessionId:  created.GetSessionId(),
		OptionIds:  []string{optionID},
		Confidence: sessionv1.ConfidenceLevel(99),
	})
	if status.Code(err) != codes.InvalidArgument {
		t.Fatalf("unknown confidence code = %v, want InvalidArgument", status.Code(err))
	}
	assertNoSavedAnswer(t, created.GetSessionId(), "student-1")
}

func assertSavedAnswer(t *testing.T, sessionID, userID, optionID string) {
	t.Helper()

	pool := openTestPool(t)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var count int
	err := pool.QueryRow(
		ctx,
		`SELECT COUNT(*)
		 FROM session_answers
		 WHERE session_id = $1 AND user_id = $2 AND $3 = ANY(option_ids)`,
		sessionID,
		userID,
		optionID,
	).Scan(&count)
	if err != nil {
		t.Fatalf("load saved answer: %v", err)
	}
	if count != 1 {
		t.Fatalf("expected one saved answer, got %d", count)
	}
}

func assertSavedConfidence(t *testing.T, sessionID, userID, want string) {
	t.Helper()

	pool := openTestPool(t)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var confidence string
	err := pool.QueryRow(
		ctx,
		`SELECT confidence FROM session_answers WHERE session_id = $1 AND user_id = $2`,
		sessionID,
		userID,
	).Scan(&confidence)
	if err != nil {
		t.Fatalf("load saved confidence: %v", err)
	}
	if confidence != want {
		t.Fatalf("saved confidence = %q, want %q", confidence, want)
	}
}

func startQuizClient(t *testing.T, quiz *quizv1.Quiz) sessionv1.SessionServiceClient {
	t.Helper()
	client, _ := startSessionServerWithIdentity(t, &fakeIdentityServer{
		users: map[string]*identityv1.GetUserResponse{
			"prof-1":    professorUser(),
			"student-1": studentUser("student-1", true),
		},
	}, quiz)
	return client
}

func multipleChoiceQuiz() *quizv1.Quiz {
	quiz := sampleQuiz()
	quiz.Questions[0].Type = questionbankv1.QuestionType_QUESTION_TYPE_MULTIPLE_CHOICE
	quiz.Questions[0].Text = "Pick the even numbers"
	quiz.Questions[0].Options = []*questionbankv1.AnswerOption{
		{Id: "opt-even-a", Text: "2", IsCorrect: true},
		{Id: "opt-even-b", Text: "4", IsCorrect: true},
		{Id: "opt-odd", Text: "3", IsCorrect: false},
	}
	return quiz
}
