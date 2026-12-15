package postgres

import (
	"context"
	"testing"
	"time"
)

func TestJoinCodeUniqueAmongNonFinishedSessions(t *testing.T) {
	pool := requirePostgres(t)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	insert := `
		INSERT INTO sessions (
			owner_id, source_quiz_id, title, join_code,
			time_per_question_seconds, speed_bonus_enabled
		) VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id::text
	`

	var firstID string
	if err := pool.QueryRow(
		ctx,
		insert,
		"prof-1",
		"quiz-1",
		"First",
		"CODE12",
		20,
		false,
	).Scan(&firstID); err != nil {
		t.Fatalf("insert first session: %v", err)
	}

	t.Cleanup(func() {
		cleanupCtx, cleanupCancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cleanupCancel()
		_, _ = pool.Exec(cleanupCtx, `DELETE FROM sessions WHERE join_code = $1`, "CODE12")
	})

	var secondID string
	err := pool.QueryRow(
		ctx,
		insert,
		"prof-2",
		"quiz-2",
		"Second",
		"CODE12",
		20,
		false,
	).Scan(&secondID)
	if err == nil {
		t.Fatal("expected unique join_code among non-finished sessions")
	}
}

func TestFinishedSessionDoesNotBlockJoinCodeReuse(t *testing.T) {
	pool := requirePostgres(t)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var finishedID string
	if err := pool.QueryRow(
		ctx,
		`INSERT INTO sessions (
			owner_id, source_quiz_id, title, join_code, state,
			time_per_question_seconds, speed_bonus_enabled
		) VALUES ($1, $2, $3, $4, 'finished', $5, $6)
		RETURNING id::text`,
		"prof-1",
		"quiz-1",
		"Finished",
		"REUSE1",
		15,
		true,
	).Scan(&finishedID); err != nil {
		t.Fatalf("insert finished session: %v", err)
	}

	var reusedID string
	if err := pool.QueryRow(
		ctx,
		`INSERT INTO sessions (
			owner_id, source_quiz_id, title, join_code,
			time_per_question_seconds, speed_bonus_enabled
		) VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id::text`,
		"prof-2",
		"quiz-2",
		"Reuse",
		"REUSE1",
		15,
		false,
	).Scan(&reusedID); err != nil {
		t.Fatalf("reuse join_code after finished: %v", err)
	}

	t.Cleanup(func() {
		cleanupCtx, cleanupCancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cleanupCancel()
		_, _ = pool.Exec(
			cleanupCtx,
			`DELETE FROM sessions WHERE id = $1 OR id = $2`,
			finishedID,
			reusedID,
		)
	})
}

func TestQuestionsAndOptionsPersistCopy(t *testing.T) {
	pool := requirePostgres(t)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var sessionID string
	if err := pool.QueryRow(
		ctx,
		`INSERT INTO sessions (
			owner_id, source_quiz_id, title, join_code,
			time_per_question_seconds, speed_bonus_enabled
		) VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id::text`,
		"prof-1",
		"quiz-copy",
		"Copied quiz",
		"COPY01",
		25,
		true,
	).Scan(&sessionID); err != nil {
		t.Fatalf("insert session: %v", err)
	}

	t.Cleanup(func() {
		cleanupCtx, cleanupCancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cleanupCancel()
		_, _ = pool.Exec(cleanupCtx, `DELETE FROM sessions WHERE id = $1`, sessionID)
	})

	var questionID string
	if err := pool.QueryRow(
		ctx,
		`INSERT INTO session_questions (
			session_id, position, source_question_id, question_type, text
		) VALUES ($1, $2, $3, $4, $5)
		RETURNING id::text`,
		sessionID,
		1,
		"q-source-1",
		"SINGLE_CHOICE",
		"What is 2+2?",
	).Scan(&questionID); err != nil {
		t.Fatalf("insert session question: %v", err)
	}

	if _, err := pool.Exec(
		ctx,
		`INSERT INTO session_options (
			session_question_id, source_option_id, position, text, is_correct
		) VALUES
			($1, $2, $3, $4, $5),
			($1, $6, $7, $8, $9)`,
		questionID,
		"opt-a",
		1,
		"4",
		true,
		"opt-b",
		2,
		"5",
		false,
	); err != nil {
		t.Fatalf("insert session options: %v", err)
	}

	var (
		position int
		text     string
	)
	if err := pool.QueryRow(
		ctx,
		`SELECT position, text FROM session_questions WHERE id = $1`,
		questionID,
	).Scan(&position, &text); err != nil {
		t.Fatalf("load session question: %v", err)
	}
	if position != 1 || text != "What is 2+2?" {
		t.Errorf("unexpected question copy: position=%d text=%q", position, text)
	}

	rows, err := pool.Query(
		ctx,
		`SELECT source_option_id, position, text, is_correct
		 FROM session_options
		 WHERE session_question_id = $1
		 ORDER BY position`,
		questionID,
	)
	if err != nil {
		t.Fatalf("load session options: %v", err)
	}
	defer rows.Close()

	type option struct {
		id        string
		position  int
		text      string
		isCorrect bool
	}
	var options []option
	for rows.Next() {
		var item option
		if err := rows.Scan(&item.id, &item.position, &item.text, &item.isCorrect); err != nil {
			t.Fatalf("scan option: %v", err)
		}
		options = append(options, item)
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("iterate options: %v", err)
	}

	if len(options) != 2 {
		t.Fatalf("expected 2 options, got %d", len(options))
	}
	if options[0].id != "opt-a" || options[0].position != 1 || options[0].text != "4" || !options[0].isCorrect {
		t.Errorf("unexpected first option: %+v", options[0])
	}
	if options[1].id != "opt-b" || options[1].position != 2 || options[1].text != "5" || options[1].isCorrect {
		t.Errorf("unexpected second option: %+v", options[1])
	}
}
