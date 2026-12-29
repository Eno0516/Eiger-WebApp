package postgres

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/enoro/eiger-webapp/miniapps/event/backend/internal/domain"
	"github.com/enoro/eiger-webapp/miniapps/event/backend/internal/domain/entity"
)

type AnnouncementRepository struct {
	db *pgxpool.Pool
}

func NewAnnouncementRepository(db *pgxpool.Pool) *AnnouncementRepository {
	return &AnnouncementRepository{db: db}
}

const announcementColumns = `id, event_id, scheduled_at, status, sent_at, created_at, updated_at`

func scanAnnouncement(row pgx.Row) (entity.Announcement, error) {
	var a entity.Announcement
	var status string
	err := row.Scan(&a.ID, &a.EventID, &a.ScheduledAt, &status, &a.SentAt, &a.CreatedAt, &a.UpdatedAt)
	a.Status = entity.AnnouncementStatus(status)
	return a, err
}

func (r *AnnouncementRepository) Create(ctx context.Context, a entity.Announcement) error {
	_, err := r.db.Exec(ctx, `
		INSERT INTO event_announcements (id, event_id, scheduled_at, status, sent_at, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)`,
		a.ID, a.EventID, a.ScheduledAt, string(a.Status), a.SentAt, a.CreatedAt, a.UpdatedAt)
	return err
}

func (r *AnnouncementRepository) FindByID(ctx context.Context, id string) (entity.Announcement, error) {
	a, err := scanAnnouncement(r.db.QueryRow(ctx, `SELECT `+announcementColumns+` FROM event_announcements WHERE id = $1`, id))
	if errors.Is(err, pgx.ErrNoRows) {
		return entity.Announcement{}, domain.ErrNotFound
	}
	return a, err
}

func (r *AnnouncementRepository) ListByEvent(ctx context.Context, eventID string) ([]entity.Announcement, error) {
	rows, err := r.db.Query(ctx, `SELECT `+announcementColumns+` FROM event_announcements WHERE event_id = $1 ORDER BY scheduled_at, id`, eventID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []entity.Announcement
	for rows.Next() {
		a, err := scanAnnouncement(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

// updateScheduled は、送信待ちの行だけを更新する(確認と更新を 1 文で行う)。
// 更新できなかったときに、存在しないのか、送信待ちではないのかを調べる。
func (r *AnnouncementRepository) updateScheduled(ctx context.Context, id, set string, args ...any) error {
	tag, err := r.db.Exec(ctx, `UPDATE event_announcements SET `+set+` WHERE id = $1 AND status = 'scheduled'`, append([]any{id}, args...)...)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 1 {
		return nil
	}
	var exists bool
	if err := r.db.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM event_announcements WHERE id = $1)`, id).Scan(&exists); err != nil {
		return err
	}
	if !exists {
		return domain.ErrNotFound
	}
	return domain.ErrNotScheduled
}

func (r *AnnouncementRepository) Reschedule(ctx context.Context, id string, at, now time.Time) error {
	return r.updateScheduled(ctx, id, `scheduled_at = $2, updated_at = $3`, at, now)
}

func (r *AnnouncementRepository) Cancel(ctx context.Context, id string, now time.Time) error {
	return r.updateScheduled(ctx, id, `status = 'cancelled', updated_at = $2`, now)
}
