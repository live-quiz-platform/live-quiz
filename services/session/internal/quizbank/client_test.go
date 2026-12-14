package quizbank

import (
	"context"
	"net"
	"testing"
	"time"

	questionbankv1 "github.com/live-quiz-platform/live-quiz/services/session/api/question_bank/v1"
	quizv1 "github.com/live-quiz-platform/live-quiz/services/session/api/quiz/v1"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
	"google.golang.org/grpc/test/bufconn"
)

func errQuizNotFound() error {
	return status.Error(codes.NotFound, "quiz not found")
}

const bufSize = 1024 * 1024

type fakeQuizService struct {
	quizv1.UnimplementedQuizServiceServer
	quiz     *quizv1.Quiz
	userID   string
	userRole string
	quizID   string
}

func (s *fakeQuizService) GetQuiz(
	ctx context.Context,
	req *quizv1.GetQuizRequest,
) (*quizv1.GetQuizResponse, error) {
	md, _ := metadata.FromIncomingContext(ctx)
	if values := md.Get("x-user-id"); len(values) > 0 {
		s.userID = values[0]
	}
	if values := md.Get("x-user-role"); len(values) > 0 {
		s.userRole = values[0]
	}
	s.quizID = req.GetId()

	if s.quiz == nil || s.quiz.GetId() != req.GetId() {
		return nil, errQuizNotFound()
	}
	return &quizv1.GetQuizResponse{Quiz: s.quiz}, nil
}

func startFakeQuizBank(t *testing.T, quiz *quizv1.Quiz) (*grpc.ClientConn, *fakeQuizService) {
	t.Helper()

	listener := bufconn.Listen(bufSize)
	server := grpc.NewServer()
	fake := &fakeQuizService{quiz: quiz}
	quizv1.RegisterQuizServiceServer(server, fake)

	go func() {
		_ = server.Serve(listener)
	}()
	t.Cleanup(server.Stop)

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	connection, err := grpc.DialContext(
		ctx,
		"bufnet",
		grpc.WithContextDialer(func(context.Context, string) (net.Conn, error) {
			return listener.Dial()
		}),
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithBlock(),
	)
	if err != nil {
		t.Fatalf("dial fake quiz-bank: %v", err)
	}
	t.Cleanup(func() {
		_ = connection.Close()
	})

	return connection, fake
}

func sampleProtoQuiz() *quizv1.Quiz {
	return &quizv1.Quiz{
		Id:      "quiz-1",
		OwnerId: "prof-1",
		Title:   "Copied quiz",
		Settings: &quizv1.QuizSettings{
			TimePerQuestionSeconds: 30,
			SpeedBonusEnabled:      true,
		},
		Questions: []*quizv1.QuizQuestion{
			{
				Position:         1,
				SourceQuestionId: "q-1",
				Type:             questionbankv1.QuestionType_QUESTION_TYPE_MULTIPLE_CHOICE,
				Text:             "Pick primes",
				Options: []*questionbankv1.AnswerOption{
					{Id: "o-1", Text: "2", IsCorrect: true},
					{Id: "o-2", Text: "4", IsCorrect: false},
					{Id: "o-3", Text: "3", IsCorrect: true},
				},
			},
		},
	}
}

func TestGetQuizSendsProfessorTeacherMetadata(t *testing.T) {
	connection, fake := startFakeQuizBank(t, sampleProtoQuiz())
	client := NewClient(connection)

	_, err := client.GetQuiz(context.Background(), "prof-9", "quiz-1")
	if err != nil {
		t.Fatalf("GetQuiz: %v", err)
	}
	if fake.userID != "prof-9" {
		t.Errorf("expected x-user-id prof-9, got %q", fake.userID)
	}
	if fake.userRole != "TEACHER" {
		t.Errorf("expected x-user-role TEACHER, got %q", fake.userRole)
	}
	if fake.quizID != "quiz-1" {
		t.Errorf("expected quiz id quiz-1, got %q", fake.quizID)
	}
}

func TestGetQuizMapsTitleOrderOptionsAndSettings(t *testing.T) {
	connection, _ := startFakeQuizBank(t, sampleProtoQuiz())
	client := NewClient(connection)

	quiz, err := client.GetQuiz(context.Background(), "prof-1", "quiz-1")
	if err != nil {
		t.Fatalf("GetQuiz: %v", err)
	}

	if quiz.ID != "quiz-1" || quiz.Title != "Copied quiz" {
		t.Errorf("unexpected quiz identity: %+v", quiz)
	}
	if quiz.TimePerQuestionSeconds != 30 || !quiz.SpeedBonusEnabled {
		t.Errorf("unexpected settings: %+v", quiz)
	}
	if len(quiz.Questions) != 1 {
		t.Fatalf("expected 1 question, got %d", len(quiz.Questions))
	}
	question := quiz.Questions[0]
	if question.Position != 1 || question.SourceQuestionID != "q-1" {
		t.Errorf("unexpected question order: %+v", question)
	}
	if question.Type != "MULTIPLE_CHOICE" || question.Text != "Pick primes" {
		t.Errorf("unexpected question copy: %+v", question)
	}
	if len(question.Options) != 3 {
		t.Fatalf("expected 3 options, got %d", len(question.Options))
	}
	if question.Options[0].ID != "o-1" || question.Options[0].Text != "2" || !question.Options[0].IsCorrect {
		t.Errorf("unexpected first option: %+v", question.Options[0])
	}
	if question.Options[2].ID != "o-3" || !question.Options[2].IsCorrect {
		t.Errorf("unexpected third option: %+v", question.Options[2])
	}
}
