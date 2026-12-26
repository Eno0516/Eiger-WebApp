package postgres

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/enoro/eiger-webapp/miniapps/event/backend/internal/domain/entity"
)

// options は、NULL にならないよう、nil を空の配列にする(列は NOT NULL)。
func options(o []string) []string {
	if o == nil {
		return []string{}
	}
	return o
}

// emptyToNil は、空の配列で返ってきた選択肢を、nil に戻す(自由入力の質問は、選択肢を持たない)。
func emptyToNil(o []string) []string {
	if len(o) == 0 {
		return nil
	}
	return o
}

type DefaultQuestionRepository struct {
	db *pgxpool.Pool
}

func NewDefaultQuestionRepository(db *pgxpool.Pool) *DefaultQuestionRepository {
	return &DefaultQuestionRepository{db: db}
}

func (r *DefaultQuestionRepository) List(ctx context.Context, circleID string) ([]entity.QuestionDraft, error) {
	rows, err := r.db.Query(ctx, `SELECT label, kind, options, required FROM event_default_questions WHERE circle_id = $1 ORDER BY position`, circleID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []entity.QuestionDraft{}
	for rows.Next() {
		var d entity.QuestionDraft
		if err := rows.Scan(&d.Label, &d.Kind, &d.Options, &d.Required); err != nil {
			return nil, err
		}
		d.Options = emptyToNil(d.Options)
		out = append(out, d)
	}
	return out, rows.Err()
}

func (r *DefaultQuestionRepository) Replace(ctx context.Context, circleID string, questions []entity.QuestionDraft) error {
	return inTx(ctx, r.db, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `DELETE FROM event_default_questions WHERE circle_id = $1`, circleID); err != nil {
			return err
		}
		for i, d := range questions {
			if _, err := tx.Exec(ctx, `
				INSERT INTO event_default_questions (circle_id, position, label, kind, options, required)
				VALUES ($1, $2, $3, $4, $5, $6)`,
				circleID, i, d.Label, string(d.Kind), options(d.Options), d.Required); err != nil {
				return err
			}
		}
		return nil
	})
}

type EventQuestionRepository struct {
	db *pgxpool.Pool
}

func NewEventQuestionRepository(db *pgxpool.Pool) *EventQuestionRepository {
	return &EventQuestionRepository{db: db}
}

func (r *EventQuestionRepository) ListByEvent(ctx context.Context, eventID string) ([]entity.Question, error) {
	rows, err := r.db.Query(ctx, `SELECT id, label, kind, options, required FROM event_questions WHERE event_id = $1 ORDER BY position`, eventID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []entity.Question{}
	for rows.Next() {
		var q entity.Question
		if err := rows.Scan(&q.ID, &q.Label, &q.Kind, &q.Options, &q.Required); err != nil {
			return nil, err
		}
		q.Options = emptyToNil(q.Options)
		out = append(out, q)
	}
	return out, rows.Err()
}

func (r *EventQuestionRepository) Replace(ctx context.Context, eventID string, questions []entity.Question) error {
	return inTx(ctx, r.db, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `DELETE FROM event_questions WHERE event_id = $1`, eventID); err != nil {
			return err
		}
		for i, q := range questions {
			if _, err := tx.Exec(ctx, `
				INSERT INTO event_questions (id, event_id, position, label, kind, options, required)
				VALUES ($1, $2, $3, $4, $5, $6, $7)`,
				q.ID, eventID, i, q.Label, string(q.Kind), options(q.Options), q.Required); err != nil {
				return err
			}
		}
		return nil
	})
}

// inTx は、fn をトランザクションの中で実行する。fn がエラーを返したら、すべて取り消す。
func inTx(ctx context.Context, db *pgxpool.Pool, fn func(tx pgx.Tx) error) error {
	tx, err := db.Begin(ctx)
	if err != nil {
		return err
	}
	if err := fn(tx); err != nil {
		_ = tx.Rollback(ctx)
		return err
	}
	return tx.Commit(ctx)
}
