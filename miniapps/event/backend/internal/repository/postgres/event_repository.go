// Package postgres は、repository の PostgreSQL 実装。
// 振る舞いは memory 実装と同じ契約テスト(internal/repository/repotest)で揃えている。
package postgres

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/enoro/eiger-webapp/miniapps/event/backend/internal/domain"
	"github.com/enoro/eiger-webapp/miniapps/event/backend/internal/domain/entity"
)

type EventRepository struct {
	db *pgxpool.Pool
}

func NewEventRepository(db *pgxpool.Pool) *EventRepository {
	return &EventRepository{db: db}
}

const eventColumns = `id, circle_id, title, date, description, participant_notes, line_group_url, created_at, updated_at`

func scanEvent(row pgx.Row) (entity.Event, error) {
	var e entity.Event
	err := row.Scan(&e.ID, &e.CircleID, &e.Title, &e.Date, &e.Description, &e.ParticipantNotes, &e.LineGroupURL, &e.CreatedAt, &e.UpdatedAt)
	return e, err
}

func (r *EventRepository) Save(ctx context.Context, e entity.Event) error {
	_, err := r.db.Exec(ctx, `
		INSERT INTO event_events (id, circle_id, title, date, description, participant_notes, line_group_url, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
		ON CONFLICT (id) DO UPDATE SET
			title = EXCLUDED.title, date = EXCLUDED.date, description = EXCLUDED.description,
			participant_notes = EXCLUDED.participant_notes, line_group_url = EXCLUDED.line_group_url,
			updated_at = EXCLUDED.updated_at`,
		e.ID, e.CircleID, e.Title, e.Date, e.Description, e.ParticipantNotes, e.LineGroupURL, e.CreatedAt, e.UpdatedAt)
	return err
}

func (r *EventRepository) FindByID(ctx context.Context, id string) (entity.Event, error) {
	e, err := scanEvent(r.db.QueryRow(ctx, `SELECT `+eventColumns+` FROM event_events WHERE id = $1`, id))
	if errors.Is(err, pgx.ErrNoRows) {
		return entity.Event{}, domain.ErrNotFound
	}
	return e, err
}

func (r *EventRepository) ListByCircle(ctx context.Context, circleID string) ([]entity.Event, error) {
	rows, err := r.db.Query(ctx, `SELECT `+eventColumns+` FROM event_events WHERE circle_id = $1 ORDER BY date DESC, id`, circleID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []entity.Event
	for rows.Next() {
		e, err := scanEvent(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	return out, rows.Err()
}
