package postgres

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/enoro/eiger-webapp/miniapps/event/backend/internal/domain"
	"github.com/enoro/eiger-webapp/miniapps/event/backend/internal/domain/entity"
)

type ParticipationRepository struct {
	db *pgxpool.Pool
}

func NewParticipationRepository(db *pgxpool.Pool) *ParticipationRepository {
	return &ParticipationRepository{db: db}
}

const participationColumns = `event_id, user_id, status, answers, created_at, updated_at`

func scanParticipation(row pgx.Row) (entity.Participation, error) {
	var p entity.Participation
	if err := row.Scan(&p.EventID, &p.UserID, &p.Status, &p.Answers, &p.CreatedAt, &p.UpdatedAt); err != nil {
		return entity.Participation{}, err
	}
	if p.Answers == nil {
		p.Answers = map[string][]string{}
	}
	return p, nil
}

func (r *ParticipationRepository) Create(ctx context.Context, p entity.Participation) error {
	answers := p.Answers
	if answers == nil {
		answers = map[string][]string{}
	}
	_, err := r.db.Exec(ctx, `
		INSERT INTO event_participants (event_id, user_id, status, answers, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6)`,
		p.EventID, p.UserID, string(p.Status), answers, p.CreatedAt, p.UpdatedAt)
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" { // unique_violation
		return domain.ErrAlreadyApplied
	}
	return err
}

func (r *ParticipationRepository) Find(ctx context.Context, eventID, userID string) (entity.Participation, error) {
	p, err := scanParticipation(r.db.QueryRow(ctx,
		`SELECT `+participationColumns+` FROM event_participants WHERE event_id = $1 AND user_id = $2`, eventID, userID))
	if errors.Is(err, pgx.ErrNoRows) {
		return entity.Participation{}, domain.ErrNotFound
	}
	return p, err
}

func (r *ParticipationRepository) UpdateAnswers(ctx context.Context, eventID, userID string, answers map[string][]string, at time.Time) error {
	if answers == nil {
		answers = map[string][]string{}
	}
	tag, err := r.db.Exec(ctx,
		`UPDATE event_participants SET answers = $3, updated_at = $4 WHERE event_id = $1 AND user_id = $2`,
		eventID, userID, answers, at)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func (r *ParticipationRepository) Delete(ctx context.Context, eventID, userID string) error {
	_, err := r.db.Exec(ctx, `DELETE FROM event_participants WHERE event_id = $1 AND user_id = $2`, eventID, userID)
	return err
}

func (r *ParticipationRepository) ListByEvent(ctx context.Context, eventID string) ([]entity.Participation, error) {
	rows, err := r.db.Query(ctx,
		`SELECT `+participationColumns+` FROM event_participants WHERE event_id = $1 ORDER BY created_at, user_id`, eventID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []entity.Participation{}
	for rows.Next() {
		p, err := scanParticipation(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

func (r *ParticipationRepository) HasApplications(ctx context.Context, eventID string) (bool, error) {
	var ok bool
	err := r.db.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM event_participants WHERE event_id = $1)`, eventID).Scan(&ok)
	return ok, err
}
