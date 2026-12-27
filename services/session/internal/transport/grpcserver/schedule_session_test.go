package grpcserver

import (
	"context"
	"testing"
	"time"

	sessionv1 "github.com/live-quiz-platform/live-quiz/services/session/api/session/v1"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func TestScheduleSessionPastTimeIsFailedPrecondition(t *testing.T) {
	client := startSessionClient(t, professorUser(), sampleQuiz())

	ctx, cancel := context.WithTimeout(callerContext("prof-1", "professor"), 5*time.Second)
	defer cancel()

	_, err := client.ScheduleSession(ctx, &sessionv1.ScheduleSessionRequest{
		QuizId:      "quiz-1",
		ScheduledAt: timestamppb.New(time.Now().UTC().Add(-time.Hour)),
		CourseId:    "course-1",
	})
	if status.Code(err) != codes.FailedPrecondition {
		t.Fatalf("past ScheduleSession code = %v, want FailedPrecondition", status.Code(err))
	}
}

func TestScheduleSessionOpenLobbyAndImmutableCopy(t *testing.T) {
	quiz := sampleQuiz()
	client := startSessionClient(t, professorUser(), quiz)

	ctx, cancel := context.WithTimeout(callerContext("prof-1", "professor"), 8*time.Second)
	defer cancel()

	scheduledAt := time.Now().UTC().Add(2 * time.Hour)
	created, err := client.ScheduleSession(ctx, &sessionv1.ScheduleSessionRequest{
		QuizId:      "quiz-1",
		ScheduledAt: timestamppb.New(scheduledAt),
		CourseId:    "course-1",
	})
	if err != nil {
		t.Fatalf("ScheduleSession: %v", err)
	}
	if created.GetState() != sessionv1.SessionState_SESSION_STATE_SCHEDULED {
		t.Fatalf("state = %s, want scheduled", created.GetState())
	}
	if created.GetSessionId() == "" {
		t.Fatal("expected session id")
	}

	got, err := client.GetSession(ctx, &sessionv1.GetSessionRequest{SessionId: created.GetSessionId()})
	if err != nil {
		t.Fatalf("GetSession: %v", err)
	}
	if got.GetState() != sessionv1.SessionState_SESSION_STATE_SCHEDULED {
		t.Fatalf("GetSession state = %s, want scheduled", got.GetState())
	}
	if got.GetJoinCode() != "" {
		t.Fatalf("scheduled join_code = %q, want empty", got.GetJoinCode())
	}
	if got.GetQuestion() != nil {
		t.Fatal("scheduled session must not expose a live question")
	}

	assertScheduledQuizCopy(t, created.GetSessionId(), "Seminar quiz", "What is 2+2?")

	quiz.Title = "Edited after schedule"
	quiz.Questions[0].Text = "Edited question"
	quiz.Settings.TimePerQuestionSeconds = 99
	quiz.Settings.SpeedBonusEnabled = false
	quiz.Questions[0].Options[0].IsCorrect = false
	quiz.Questions[0].Options[1].IsCorrect = true

	assertScheduledQuizCopy(t, created.GetSessionId(), "Seminar quiz", "What is 2+2?")

	_, err = client.StartSession(ctx, &sessionv1.StartSessionRequest{SessionId: created.GetSessionId()})
	if status.Code(err) != codes.FailedPrecondition {
		t.Fatalf("StartSession on scheduled code = %v, want FailedPrecondition", status.Code(err))
	}

	opened, err := client.OpenLobby(ctx, &sessionv1.OpenLobbyRequest{SessionId: created.GetSessionId()})
	if err != nil {
		t.Fatalf("OpenLobby: %v", err)
	}
	if opened.GetState() != sessionv1.SessionState_SESSION_STATE_LOBBY {
		t.Fatalf("OpenLobby state = %s, want lobby", opened.GetState())
	}
	if opened.GetJoinCode() == "" {
		t.Fatal("OpenLobby must issue a join code")
	}
	if len(opened.GetJoinCode()) != 6 {
		t.Fatalf("join code length = %d, want 6", len(opened.GetJoinCode()))
	}

	lobby, err := client.GetSession(ctx, &sessionv1.GetSessionRequest{SessionId: created.GetSessionId()})
	if err != nil {
		t.Fatalf("GetSession after OpenLobby: %v", err)
	}
	if lobby.GetState() != sessionv1.SessionState_SESSION_STATE_LOBBY {
		t.Fatalf("after OpenLobby state = %s, want lobby", lobby.GetState())
	}
	if lobby.GetJoinCode() != opened.GetJoinCode() {
		t.Fatalf("lobby join_code = %q, want %q", lobby.GetJoinCode(), opened.GetJoinCode())
	}
}

func assertScheduledQuizCopy(t *testing.T, sessionID, wantTitle, wantQuestion string) {
	t.Helper()
	pool := openTestPool(t)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var title string
	var timePerQuestion int
	var speedBonus bool
	err := pool.QueryRow(
		ctx,
		`SELECT title, time_per_question_seconds, speed_bonus_enabled
		 FROM sessions WHERE id = $1`,
		sessionID,
	).Scan(&title, &timePerQuestion, &speedBonus)
	if err != nil {
		t.Fatalf("load scheduled session: %v", err)
	}
	if title != wantTitle {
		t.Fatalf("saved title = %q, want %q", title, wantTitle)
	}
	if timePerQuestion != 20 || !speedBonus {
		t.Fatalf("saved settings = {%d %v}, want {20 true}", timePerQuestion, speedBonus)
	}

	var questionText string
	var firstCorrect bool
	var secondCorrect bool
	err = pool.QueryRow(
		ctx,
		`SELECT q.text, o1.is_correct, o2.is_correct
		 FROM session_questions q
		 JOIN session_options o1 ON o1.session_question_id = q.id AND o1.position = 1
		 JOIN session_options o2 ON o2.session_question_id = q.id AND o2.position = 2
		 WHERE q.session_id = $1 AND q.position = 1`,
		sessionID,
	).Scan(&questionText, &firstCorrect, &secondCorrect)
	if err != nil {
		t.Fatalf("load scheduled question copy: %v", err)
	}
	if questionText != wantQuestion {
		t.Fatalf("saved question = %q, want %q", questionText, wantQuestion)
	}
	if !firstCorrect || secondCorrect {
		t.Fatalf("saved correctness = {%v %v}, want {true false}", firstCorrect, secondCorrect)
	}
}
