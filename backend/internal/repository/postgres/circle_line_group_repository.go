package postgres

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	domainrepo "github.com/enoro/eiger-webapp/backend/internal/domain/repository"
	"github.com/enoro/eiger-webapp/backend/pkg/apperrors"
)

var _ domainrepo.CircleLineGroupRepository = (*CircleLineGroupRepository)(nil)

// CircleLineGroupRepository は、サークルと LINE グループの対応(circle_line_groups)。
type CircleLineGroupRepository struct {
	db *pgxpool.Pool
}

func NewCircleLineGroupRepository(db *pgxpool.Pool) *CircleLineGroupRepository {
	return &CircleLineGroupRepository{db: db}
}

func (r *CircleLineGroupRepository) Link(ctx context.Context, circleID, groupID string) error {
	uid, err := parseUUID(circleID)
	if err != nil {
		return apperrors.ErrNotFound
	}
	_, err = r.db.Exec(ctx, `
		INSERT INTO circle_line_groups (circle_id, group_id) VALUES ($1, $2)
		ON CONFLICT (circle_id) DO UPDATE SET group_id = EXCLUDED.group_id, linked_at = now()`, uid, groupID)
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" { // group_id が、別のサークルに紐づいている
		return apperrors.NewConflict("line group already linked", err)
	}
	return err
}

func (r *CircleLineGroupRepository) FindGroupID(ctx context.Context, circleID string) (string, error) {
	uid, err := parseUUID(circleID)
	if err != nil {
		return "", apperrors.ErrNotFound
	}
	var groupID string
	err = r.db.QueryRow(ctx, `SELECT group_id FROM circle_line_groups WHERE circle_id = $1`, uid).Scan(&groupID)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", apperrors.ErrNotFound
	}
	return groupID, err
}

func (r *CircleLineGroupRepository) FindCircleIDByGroup(ctx context.Context, groupID string) (string, error) {
	var id pgtype.UUID
	err := r.db.QueryRow(ctx, `SELECT circle_id FROM circle_line_groups WHERE group_id = $1`, groupID).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", apperrors.ErrNotFound
	}
	if err != nil {
		return "", err
	}
	return uuidToString(id), nil
}
