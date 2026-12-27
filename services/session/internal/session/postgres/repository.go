package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/live-quiz-platform/live-quiz/services/session/internal/session"
)

type Repository struct {
	pool *pgxpool.Pool
}

func NewRepository(pool *pgxpool.Pool) *Repository {
	return &Repository{pool: pool}
}

func (r *Repository) Save(ctx context.Context, item session.Session) (session.Session, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return session.Session{}, fmt.Errorf("begin session save: %w", err)
	}
	defer tx.Rollback(ctx)

	if item.State == "" {
		item.State = session.StateLobby
	}

	err = tx.QueryRow(
		ctx,
		`INSERT INTO sessions (
			owner_id,
			source_quiz_id,
			title,
			join_code,
			state,
			time_per_question_seconds,
			speed_bonus_enabled
		) VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id::text, created_at, current_question_position, deadline_at`,
		item.OwnerID,
		item.SourceQuizID,
		item.Title,
		item.JoinCode,
		item.State,
		item.TimePerQuestionSeconds,
		item.SpeedBonusEnabled,
	).Scan(
		&item.ID,
		&item.CreatedAt,
		&item.CurrentQuestionPosition,
		&item.DeadlineAt,
	)
	if err != nil {
		return session.Session{}, fmt.Errorf("insert session: %w", err)
	}

	for i := range item.Questions {
		question := &item.Questions[i]
		err = tx.QueryRow(
			ctx,
			`INSERT INTO session_questions (
				session_id, position, source_question_id, question_type, text
			) VALUES ($1, $2, $3, $4, $5)
			RETURNING id::text`,
			item.ID,
			question.Position,
			question.SourceQuestionID,
			question.Type,
			question.Text,
		).Scan(&question.ID)
		if err != nil {
			return session.Session{}, fmt.Errorf("insert session question: %w", err)
		}

		for j := range question.Options {
			option := &question.Options[j]
			err = tx.QueryRow(
				ctx,
				`INSERT INTO session_options (
					session_question_id, source_option_id, position, text, is_correct
				) VALUES ($1, $2, $3, $4, $5)
				RETURNING id::text`,
				question.ID,
				option.SourceOptionID,
				option.Position,
				option.Text,
				option.IsCorrect,
			).Scan(&option.ID)
			if err != nil {
				return session.Session{}, fmt.Errorf("insert session option: %w", err)
			}
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return session.Session{}, fmt.Errorf("commit session save: %w", err)
	}

	return item, nil
}

func (r *Repository) GetByID(ctx context.Context, sessionID string) (session.Session, error) {
	var item session.Session

	err := r.pool.QueryRow(
		ctx,
		`SELECT
			id::text,
			owner_id,
			source_quiz_id,
			title,
			join_code,
			state,
			time_per_question_seconds,
			speed_bonus_enabled,
			current_question_position,
			deadline_at,
			created_at
		FROM sessions
		WHERE id = $1`,
		sessionID,
	).Scan(
		&item.ID,
		&item.OwnerID,
		&item.SourceQuizID,
		&item.Title,
		&item.JoinCode,
		&item.State,
		&item.TimePerQuestionSeconds,
		&item.SpeedBonusEnabled,
		&item.CurrentQuestionPosition,
		&item.DeadlineAt,
		&item.CreatedAt,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return session.Session{}, err
		}
		return session.Session{}, fmt.Errorf("load session: %w", err)
	}

	rows, err := r.pool.Query(
		ctx,
		`SELECT id::text, position, source_question_id, question_type, text
		 FROM session_questions
		 WHERE session_id = $1
		 ORDER BY position`,
		sessionID,
	)
	if err != nil {
		return session.Session{}, fmt.Errorf("load session questions: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var question session.Question
		if err := rows.Scan(
			&question.ID,
			&question.Position,
			&question.SourceQuestionID,
			&question.Type,
			&question.Text,
		); err != nil {
			return session.Session{}, fmt.Errorf("scan session question: %w", err)
		}

		options, err := r.loadOptions(ctx, question.ID)
		if err != nil {
			return session.Session{}, err
		}
		question.Options = options
		item.Questions = append(item.Questions, question)
	}
	if err := rows.Err(); err != nil {
		return session.Session{}, fmt.Errorf("iterate session questions: %w", err)
	}

	return item, nil
}

func (r *Repository) GetByJoinCode(ctx context.Context, code string) (session.Session, error) {
	var item session.Session

	err := r.pool.QueryRow(
		ctx,
		`SELECT
			id::text,
			owner_id,
			source_quiz_id,
			title,
			join_code,
			state,
			time_per_question_seconds,
			speed_bonus_enabled,
			current_question_position,
			deadline_at,
			created_at
		FROM sessions
		WHERE join_code = $1
		ORDER BY (state = $2), created_at DESC
		LIMIT 1`,
		code,
		session.StateFinished,
	).Scan(
		&item.ID,
		&item.OwnerID,
		&item.SourceQuizID,
		&item.Title,
		&item.JoinCode,
		&item.State,
		&item.TimePerQuestionSeconds,
		&item.SpeedBonusEnabled,
		&item.CurrentQuestionPosition,
		&item.DeadlineAt,
		&item.CreatedAt,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return session.Session{}, err
		}
		return session.Session{}, fmt.Errorf("load session by join code: %w", err)
	}

	return item, nil
}

func (r *Repository) SaveParticipant(ctx context.Context, sessionID string, participant session.Participant) error {
	_, err := r.pool.Exec(
		ctx,
		`INSERT INTO session_participants (session_id, user_id, display_name, connected)
		 VALUES ($1, $2, $3, TRUE)`,
		sessionID,
		participant.UserID,
		participant.DisplayName,
	)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return session.ErrAlreadyJoined
		}
		return fmt.Errorf("save participant: %w", err)
	}
	return nil
}

func (r *Repository) ListParticipants(ctx context.Context, sessionID string) ([]session.Participant, error) {
	rows, err := r.pool.Query(
		ctx,
		`SELECT user_id, display_name, connected
		 FROM session_participants
		 WHERE session_id = $1
		 ORDER BY joined_at, user_id`,
		sessionID,
	)
	if err != nil {
		return nil, fmt.Errorf("list participants: %w", err)
	}
	defer rows.Close()

	participants := make([]session.Participant, 0)
	for rows.Next() {
		var participant session.Participant
		if err := rows.Scan(&participant.UserID, &participant.DisplayName, &participant.Connected); err != nil {
			return nil, fmt.Errorf("scan participant: %w", err)
		}
		participants = append(participants, participant)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate participants: %w", err)
	}
	return participants, nil
}

func (r *Repository) SetParticipantConnected(
	ctx context.Context,
	sessionID string,
	userID string,
	connected bool,
) (bool, error) {
	tag, err := r.pool.Exec(
		ctx,
		`UPDATE session_participants
		 SET connected = $3
		 WHERE session_id = $1 AND user_id = $2 AND connected IS DISTINCT FROM $3`,
		sessionID,
		userID,
		connected,
	)
	if err != nil {
		return false, fmt.Errorf("set participant connected: %w", err)
	}
	return tag.RowsAffected() > 0, nil
}

func (r *Repository) HasParticipant(ctx context.Context, sessionID, userID string) (bool, error) {
	var joined bool
	err := r.pool.QueryRow(
		ctx,
		`SELECT EXISTS (
			SELECT 1
			FROM session_participants
			WHERE session_id = $1 AND user_id = $2
		)`,
		sessionID,
		userID,
	).Scan(&joined)
	if err != nil {
		return false, fmt.Errorf("check participant: %w", err)
	}
	return joined, nil
}

func (r *Repository) ListRanking(ctx context.Context, sessionID string) ([]session.RankingEntry, error) {
	rows, err := r.pool.Query(
		ctx,
		`SELECT
			p.display_name,
			COALESCE(SUM(a.score), 0) AS score
		 FROM session_participants p
		 LEFT JOIN session_answers a
		   ON a.session_id = p.session_id
		  AND a.user_id = p.user_id
		 WHERE p.session_id = $1
		 GROUP BY p.user_id, p.display_name
		 ORDER BY
			COALESCE(SUM(a.score), 0) DESC,
			MAX(a.submitted_at) ASC NULLS LAST,
			p.display_name ASC`,
		sessionID,
	)
	if err != nil {
		return nil, fmt.Errorf("list ranking: %w", err)
	}
	defer rows.Close()

	ranking := make([]session.RankingEntry, 0)
	for rows.Next() {
		var entry session.RankingEntry
		if err := rows.Scan(&entry.DisplayName, &entry.Score); err != nil {
			return nil, fmt.Errorf("scan ranking: %w", err)
		}
		ranking = append(ranking, entry)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate ranking: %w", err)
	}
	return ranking, nil
}

func (r *Repository) HasConnectedParticipant(ctx context.Context, sessionID string) (bool, error) {
	var connected bool
	err := r.pool.QueryRow(
		ctx,
		`SELECT EXISTS (
			SELECT 1
			FROM session_participants
			WHERE session_id = $1 AND connected = TRUE
		)`,
		sessionID,
	).Scan(&connected)
	if err != nil {
		return false, fmt.Errorf("check connected participant: %w", err)
	}
	return connected, nil
}

func (r *Repository) OpenFirstQuestion(ctx context.Context, sessionID string, deadline time.Time) (session.Session, error) {
	var item session.Session
	err := r.pool.QueryRow(
		ctx,
		`UPDATE sessions
		 SET state = $2,
		     current_question_position = 1,
		     deadline_at = $3
		 WHERE id = $1
		   AND state = $4
		   AND EXISTS (
		     SELECT 1
		     FROM session_participants
		     WHERE session_id = $1 AND connected = TRUE
		   )
		 RETURNING
		   id::text,
		   owner_id,
		   source_quiz_id,
		   title,
		   join_code,
		   state,
		   time_per_question_seconds,
		   speed_bonus_enabled,
		   current_question_position,
		   deadline_at,
		   created_at`,
		sessionID,
		session.StateQuestionOpen,
		deadline,
		session.StateLobby,
	).Scan(
		&item.ID,
		&item.OwnerID,
		&item.SourceQuizID,
		&item.Title,
		&item.JoinCode,
		&item.State,
		&item.TimePerQuestionSeconds,
		&item.SpeedBonusEnabled,
		&item.CurrentQuestionPosition,
		&item.DeadlineAt,
		&item.CreatedAt,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return session.Session{}, err
		}
		return session.Session{}, fmt.Errorf("open first question: %w", err)
	}
	return item, nil
}

func (r *Repository) JoinCodeHeld(ctx context.Context, code string) (bool, error) {
	var held bool
	err := r.pool.QueryRow(
		ctx,
		`SELECT EXISTS (
			SELECT 1
			FROM sessions
			WHERE join_code = $1 AND state <> $2
		)`,
		code,
		session.StateFinished,
	).Scan(&held)
	if err != nil {
		return false, fmt.Errorf("check join code: %w", err)
	}

	return held, nil
}

func (r *Repository) SaveAnswer(ctx context.Context, answer session.Answer) error {
	_, err := r.pool.Exec(
		ctx,
		`INSERT INTO session_answers (session_id, question_position, user_id, option_ids, score)
		 VALUES ($1, $2, $3, $4, $5)`,
		answer.SessionID,
		answer.QuestionPosition,
		answer.UserID,
		answer.OptionIDs,
		answer.Score,
	)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return session.ErrAlreadyAnswered
		}
		return fmt.Errorf("save answer: %w", err)
	}
	return nil
}

func (r *Repository) GetAnswerOptionIDs(
	ctx context.Context,
	sessionID string,
	userID string,
	questionPosition int,
) ([]string, bool, error) {
	var optionIDs []string
	err := r.pool.QueryRow(
		ctx,
		`SELECT option_ids
		 FROM session_answers
		 WHERE session_id = $1 AND user_id = $2 AND question_position = $3`,
		sessionID,
		userID,
		questionPosition,
	).Scan(&optionIDs)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, false, nil
		}
		return nil, false, fmt.Errorf("get answer option ids: %w", err)
	}
	return optionIDs, true, nil
}

func (r *Repository) CountAnswersForQuestion(ctx context.Context, sessionID string, questionPosition int) (int, error) {
	var count int
	err := r.pool.QueryRow(
		ctx,
		`SELECT COUNT(*)
		 FROM session_answers
		 WHERE session_id = $1 AND question_position = $2`,
		sessionID,
		questionPosition,
	).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("count answers for question: %w", err)
	}
	return count, nil
}

func (r *Repository) CountConnectedParticipants(ctx context.Context, sessionID string) (int, error) {
	var count int
	err := r.pool.QueryRow(
		ctx,
		`SELECT COUNT(*)
		 FROM session_participants
		 WHERE session_id = $1 AND connected = TRUE`,
		sessionID,
	).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("count connected participants: %w", err)
	}
	return count, nil
}

func (r *Repository) loadOptions(ctx context.Context, questionID string) ([]session.Option, error) {
	rows, err := r.pool.Query(
		ctx,
		`SELECT id::text, source_option_id, position, text, is_correct
		 FROM session_options
		 WHERE session_question_id = $1
		 ORDER BY position`,
		questionID,
	)
	if err != nil {
		return nil, fmt.Errorf("load session options: %w", err)
	}
	defer rows.Close()

	var options []session.Option
	for rows.Next() {
		var option session.Option
		if err := rows.Scan(
			&option.ID,
			&option.SourceOptionID,
			&option.Position,
			&option.Text,
			&option.IsCorrect,
		); err != nil {
			return nil, fmt.Errorf("scan session option: %w", err)
		}
		options = append(options, option)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate session options: %w", err)
	}

	return options, nil
}

func (r *Repository) OpenNextQuestion(
	ctx context.Context,
	sessionID string,
	currentPosition int,
	nextPosition int,
	deadline time.Time,
) (session.Session, error) {
	var item session.Session
	err := r.pool.QueryRow(
		ctx,
		`UPDATE sessions
		 SET state = $2,
		     current_question_position = $3,
		     deadline_at = $4
		 WHERE id = $1
		   AND state = $5
		   AND current_question_position = $6
		 RETURNING
		   id::text,
		   owner_id,
		   source_quiz_id,
		   title,
		   join_code,
		   state,
		   time_per_question_seconds,
		   speed_bonus_enabled,
		   current_question_position,
		   deadline_at,
		   created_at`,
		sessionID,
		session.StateQuestionOpen,
		nextPosition,
		deadline,
		session.StateQuestionClosed,
		currentPosition,
	).Scan(
		&item.ID,
		&item.OwnerID,
		&item.SourceQuizID,
		&item.Title,
		&item.JoinCode,
		&item.State,
		&item.TimePerQuestionSeconds,
		&item.SpeedBonusEnabled,
		&item.CurrentQuestionPosition,
		&item.DeadlineAt,
		&item.CreatedAt,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return session.Session{}, err
		}
		return session.Session{}, fmt.Errorf("open next question: %w", err)
	}
	return item, nil
}

func (r *Repository) CloseCurrentQuestion(ctx context.Context, sessionID string) (session.Session, error) {
	return r.closeQuestion(ctx, sessionID, nil)
}

func (r *Repository) CloseDueQuestion(ctx context.Context, sessionID string, now time.Time) (session.Session, error) {
	return r.closeQuestion(ctx, sessionID, &now)
}

func (r *Repository) ListDueOpenSessions(ctx context.Context, now time.Time) ([]session.Session, error) {
	rows, err := r.pool.Query(
		ctx,
		`SELECT id::text
		 FROM sessions
		 WHERE state = $1
		   AND deadline_at IS NOT NULL
		   AND deadline_at <= $2`,
		session.StateQuestionOpen,
		now,
	)
	if err != nil {
		return nil, fmt.Errorf("list due open sessions: %w", err)
	}
	defer rows.Close()

	var due []session.Session
	for rows.Next() {
		var item session.Session
		if err := rows.Scan(&item.ID); err != nil {
			return nil, fmt.Errorf("scan due session: %w", err)
		}
		due = append(due, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate due sessions: %w", err)
	}
	return due, nil
}

func (r *Repository) FinishSession(ctx context.Context, sessionID string) (session.Session, error) {
	var item session.Session
	err := r.pool.QueryRow(
		ctx,
		`UPDATE sessions
		 SET state = $2
		 WHERE id = $1
		   AND state = $3
		   AND current_question_position = (
		     SELECT MAX(position) FROM session_questions WHERE session_id = $1
		   )
		 RETURNING
		   id::text,
		   owner_id,
		   source_quiz_id,
		   title,
		   join_code,
		   state,
		   time_per_question_seconds,
		   speed_bonus_enabled,
		   current_question_position,
		   deadline_at,
		   created_at`,
		sessionID,
		session.StateFinished,
		session.StateQuestionClosed,
	).Scan(
		&item.ID,
		&item.OwnerID,
		&item.SourceQuizID,
		&item.Title,
		&item.JoinCode,
		&item.State,
		&item.TimePerQuestionSeconds,
		&item.SpeedBonusEnabled,
		&item.CurrentQuestionPosition,
		&item.DeadlineAt,
		&item.CreatedAt,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return session.Session{}, err
		}
		return session.Session{}, fmt.Errorf("finish session: %w", err)
	}
	return item, nil
}

func (r *Repository) closeQuestion(ctx context.Context, sessionID string, dueBy *time.Time) (session.Session, error) {
	query := `UPDATE sessions
		 SET state = $2
		 WHERE id = $1
		   AND state = $3`
	args := []any{sessionID, session.StateQuestionClosed, session.StateQuestionOpen}
	if dueBy != nil {
		query += ` AND deadline_at IS NOT NULL AND deadline_at <= $4`
		args = append(args, *dueBy)
	}
	query += `
		 RETURNING
		   id::text,
		   owner_id,
		   source_quiz_id,
		   title,
		   join_code,
		   state,
		   time_per_question_seconds,
		   speed_bonus_enabled,
		   current_question_position,
		   deadline_at,
		   created_at`

	var item session.Session
	err := r.pool.QueryRow(ctx, query, args...).Scan(
		&item.ID,
		&item.OwnerID,
		&item.SourceQuizID,
		&item.Title,
		&item.JoinCode,
		&item.State,
		&item.TimePerQuestionSeconds,
		&item.SpeedBonusEnabled,
		&item.CurrentQuestionPosition,
		&item.DeadlineAt,
		&item.CreatedAt,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return session.Session{}, err
		}
		return session.Session{}, fmt.Errorf("close question: %w", err)
	}
	return item, nil
}
