package quizbank

import (
	"context"
	"fmt"

	questionbankv1 "github.com/live-quiz-platform/live-quiz/services/session/api/question_bank/v1"
	quizv1 "github.com/live-quiz-platform/live-quiz/services/session/api/quiz/v1"
	"github.com/live-quiz-platform/live-quiz/services/session/internal/config"
	"github.com/live-quiz-platform/live-quiz/services/session/internal/session"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

const teacherRole = "TEACHER"

type Client struct {
	stub quizv1.QuizServiceClient
}

func NewClient(connection grpc.ClientConnInterface) *Client {
	return &Client{
		stub: quizv1.NewQuizServiceClient(connection),
	}
}

func Dial(cfg config.QuizBankConfig) (*grpc.ClientConn, *Client, error) {
	connection, err := grpc.NewClient(
		cfg.URL,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		return nil, nil, fmt.Errorf("connect to quiz-bank: %w", err)
	}

	return connection, NewClient(connection), nil
}

func (c *Client) GetQuiz(
	ctx context.Context,
	professorID string,
	quizID string,
) (session.QuizSnapshot, error) {
	ctx = metadata.AppendToOutgoingContext(
		ctx,
		"x-user-id", professorID,
		"x-user-role", teacherRole,
	)

	response, err := c.stub.GetQuiz(ctx, &quizv1.GetQuizRequest{Id: quizID})
	if err != nil {
		if status.Code(err) == codes.NotFound ||
			status.Code(err) == codes.InvalidArgument {
			return session.QuizSnapshot{}, err
		}
		return session.QuizSnapshot{}, status.Error(codes.Unavailable, "quiz-bank service is unavailable")
	}

	return snapshotFromQuiz(response.GetQuiz()), nil
}

func snapshotFromQuiz(quiz *quizv1.Quiz) session.QuizSnapshot {
	if quiz == nil {
		return session.QuizSnapshot{}
	}

	snapshot := session.QuizSnapshot{
		ID:        quiz.GetId(),
		Title:     quiz.GetTitle(),
		Questions: make([]session.QuizQuestionSnapshot, 0, len(quiz.GetQuestions())),
	}
	if settings := quiz.GetSettings(); settings != nil {
		snapshot.TimePerQuestionSeconds = int(settings.GetTimePerQuestionSeconds())
		snapshot.SpeedBonusEnabled = settings.GetSpeedBonusEnabled()
	}

	for _, question := range quiz.GetQuestions() {
		item := session.QuizQuestionSnapshot{
			Position:         int(question.GetPosition()),
			SourceQuestionID: question.GetSourceQuestionId(),
			Type:             questionTypeName(question.GetType()),
			Text:             question.GetText(),
			Options:          make([]session.QuizOptionSnapshot, 0, len(question.GetOptions())),
		}
		for _, option := range question.GetOptions() {
			item.Options = append(item.Options, session.QuizOptionSnapshot{
				ID:        option.GetId(),
				Text:      option.GetText(),
				IsCorrect: option.GetIsCorrect(),
			})
		}
		snapshot.Questions = append(snapshot.Questions, item)
	}

	return snapshot
}

func questionTypeName(questionType questionbankv1.QuestionType) string {
	switch questionType {
	case questionbankv1.QuestionType_QUESTION_TYPE_SINGLE_CHOICE:
		return "SINGLE_CHOICE"
	case questionbankv1.QuestionType_QUESTION_TYPE_TRUE_FALSE:
		return "TRUE_FALSE"
	case questionbankv1.QuestionType_QUESTION_TYPE_MULTIPLE_CHOICE:
		return "MULTIPLE_CHOICE"
	default:
		return questionType.String()
	}
}
