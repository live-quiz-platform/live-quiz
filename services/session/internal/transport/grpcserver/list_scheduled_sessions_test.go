package grpcserver

import (
	"context"
	"reflect"
	"strings"
	"testing"
	"time"

	identityv1 "github.com/live-quiz-platform/live-quiz/services/session/api/identity/v1"
	sessionv1 "github.com/live-quiz-platform/live-quiz/services/session/api/session/v1"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func TestListScheduledSessionsOwnerCourseFilterAndExcludesLobby(t *testing.T) {
	client, server := startSessionServerWithIdentity(t, &fakeIdentityServer{
		users: map[string]*identityv1.GetUserResponse{
			"prof-1": professorUser(),
			"prof-2": {
				UserId:      "prof-2",
				DisplayName: "Other Prof",
				Role:        "professor",
				IsActive:    true,
			},
		},
	}, sampleQuiz())
	assertServerHasNoNotificationClient(t, server)

	ctx1, cancel1 := context.WithTimeout(callerContext("prof-1", "professor"), 10*time.Second)
	defer cancel1()
	ctx2, cancel2 := context.WithTimeout(callerContext("prof-2", "professor"), 5*time.Second)
	defer cancel2()

	at := time.Now().UTC().Add(3 * time.Hour)
	courseA, err := client.ScheduleSession(ctx1, &sessionv1.ScheduleSessionRequest{
		QuizId:      "quiz-1",
		ScheduledAt: timestamppb.New(at),
		CourseId:    "course-a",
	})
	if err != nil {
		t.Fatalf("ScheduleSession course-a: %v", err)
	}
	courseB, err := client.ScheduleSession(ctx1, &sessionv1.ScheduleSessionRequest{
		QuizId:      "quiz-1",
		ScheduledAt: timestamppb.New(at.Add(time.Hour)),
		CourseId:    "course-b",
	})
	if err != nil {
		t.Fatalf("ScheduleSession course-b: %v", err)
	}
	opened, err := client.ScheduleSession(ctx1, &sessionv1.ScheduleSessionRequest{
		QuizId:      "quiz-1",
		ScheduledAt: timestamppb.New(at.Add(2 * time.Hour)),
		CourseId:    "course-a",
	})
	if err != nil {
		t.Fatalf("ScheduleSession to open: %v", err)
	}
	if _, err := client.OpenLobby(ctx1, &sessionv1.OpenLobbyRequest{SessionId: opened.GetSessionId()}); err != nil {
		t.Fatalf("OpenLobby: %v", err)
	}
	lobby, err := client.CreateSession(ctx1, &sessionv1.CreateSessionRequest{QuizId: "quiz-1"})
	if err != nil {
		t.Fatalf("CreateSession lobby: %v", err)
	}

	own, err := client.ListScheduledSessions(ctx1, &sessionv1.ListScheduledSessionsRequest{})
	if err != nil {
		t.Fatalf("ListScheduledSessions owner: %v", err)
	}
	assertScheduledIDs(t, own.GetSessions(), courseA.GetSessionId(), courseB.GetSessionId())
	assertScheduledIDsAbsent(t, own.GetSessions(), opened.GetSessionId(), lobby.GetSessionId())

	other, err := client.ListScheduledSessions(ctx2, &sessionv1.ListScheduledSessionsRequest{})
	if err != nil {
		t.Fatalf("ListScheduledSessions other professor: %v", err)
	}
	assertScheduledIDsAbsent(t, other.GetSessions(), courseA.GetSessionId(), courseB.GetSessionId())

	filtered, err := client.ListScheduledSessions(ctx1, &sessionv1.ListScheduledSessionsRequest{CourseId: "course-a"})
	if err != nil {
		t.Fatalf("ListScheduledSessions course-a: %v", err)
	}
	assertScheduledIDs(t, filtered.GetSessions(), courseA.GetSessionId())
	assertScheduledIDsAbsent(t, filtered.GetSessions(), courseB.GetSessionId(), opened.GetSessionId(), lobby.GetSessionId())

	for _, item := range filtered.GetSessions() {
		if item.GetCourseId() != "course-a" {
			t.Fatalf("course_id = %q, want course-a", item.GetCourseId())
		}
		if item.GetQuizId() != "quiz-1" {
			t.Fatalf("quiz_id = %q, want quiz-1", item.GetQuizId())
		}
		if item.GetTitle() == "" || item.GetScheduledAt() == nil {
			t.Fatalf("scheduled entry missing title/scheduled_at: %+v", item)
		}
	}
}

func assertScheduledIDs(t *testing.T, sessions []*sessionv1.ScheduledSession, want ...string) {
	t.Helper()
	got := map[string]bool{}
	for _, item := range sessions {
		got[item.GetSessionId()] = true
	}
	for _, id := range want {
		if !got[id] {
			t.Fatalf("expected session %s in list, got %v", id, keys(got))
		}
	}
	if len(got) != len(want) {
		t.Fatalf("list size = %d, want %d (%v)", len(got), len(want), keys(got))
	}
}

func assertScheduledIDsAbsent(t *testing.T, sessions []*sessionv1.ScheduledSession, absent ...string) {
	t.Helper()
	got := map[string]bool{}
	for _, item := range sessions {
		got[item.GetSessionId()] = true
	}
	for _, id := range absent {
		if got[id] {
			t.Fatalf("session %s must not appear in scheduled list", id)
		}
	}
}

func keys(values map[string]bool) []string {
	out := make([]string, 0, len(values))
	for key := range values {
		out = append(out, key)
	}
	return out
}

func assertServerHasNoNotificationClient(t *testing.T, server *Server) {
	t.Helper()
	typ := reflect.TypeOf(*server)
	for i := 0; i < typ.NumField(); i++ {
		name := strings.ToLower(typ.Field(i).Name)
		if strings.Contains(name, "notif") || strings.Contains(name, "notify") {
			t.Fatalf("Server must not depend on a notification client, found field %s", typ.Field(i).Name)
		}
	}
}
