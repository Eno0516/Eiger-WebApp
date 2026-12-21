package postgres

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/enoro/eiger-webapp/miniapps/car/backend/internal/domain"
	"github.com/enoro/eiger-webapp/miniapps/car/backend/internal/domain/entity"
	"github.com/enoro/eiger-webapp/miniapps/car/backend/internal/domain/valueobject"
)

type WaitlistRepository struct {
	db *pgxpool.Pool
}

func NewWaitlistRepository(db *pgxpool.Pool) *WaitlistRepository {
	return &WaitlistRepository{db: db}
}

const waitlistColumns = `id, car_id, circle_id, member_id, start_at, end_at, status, created_at`

func scanWaitlistEntry(row pgx.Row) (entity.WaitlistEntry, error) {
	var (
		w                     entity.WaitlistEntry
		start, end, createdAt time.Time
		status                string
	)
	if err := row.Scan(&w.ID, &w.CarID, &w.CircleID, &w.MemberID, &start, &end, &status, &createdAt); err != nil {
		return entity.WaitlistEntry{}, err
	}
	p, err := valueobject.NewTimeRange(start.UTC(), end.UTC())
	if err != nil {
		return entity.WaitlistEntry{}, err
	}
	w.Period = p
	w.Status = entity.WaitlistStatus(status)
	w.CreatedAt = createdAt.UTC()
	return w, nil
}

// Save はキャンセル待ちを保存する(同じ ID なら更新)。
func (r *WaitlistRepository) Save(ctx context.Context, w entity.WaitlistEntry) error {
	_, err := r.db.Exec(ctx, `
		INSERT INTO car_waitlist_entries (`+waitlistColumns+`)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		ON CONFLICT (id) DO UPDATE SET
			car_id = EXCLUDED.car_id, circle_id = EXCLUDED.circle_id, member_id = EXCLUDED.member_id,
			start_at = EXCLUDED.start_at, end_at = EXCLUDED.end_at, status = EXCLUDED.status,
			created_at = EXCLUDED.created_at`,
		w.ID, w.CarID, w.CircleID, w.MemberID, w.Period.Start(), w.Period.End(), string(w.Status), w.CreatedAt)
	return err
}

func (r *WaitlistRepository) FindByID(ctx context.Context, id string) (entity.WaitlistEntry, error) {
	w, err := scanWaitlistEntry(r.db.QueryRow(ctx, `SELECT `+waitlistColumns+` FROM car_waitlist_entries WHERE id = $1`, id))
	if errors.Is(err, pgx.ErrNoRows) {
		return entity.WaitlistEntry{}, domain.ErrNotFound
	}
	return w, err
}

// ListByCarInRange は、期間と重なる([開始, 終了) の半開区間どうし)キャンセル待ちを、申請の早い順(同時刻は ID 順)で返す。
func (r *WaitlistRepository) ListByCarInRange(ctx context.Context, carID string, period valueobject.TimeRange) ([]entity.WaitlistEntry, error) {
	return r.list(ctx, `WHERE car_id = $1 AND start_at < $3 AND end_at > $2 ORDER BY created_at, id`, carID, period.Start(), period.End())
}

// ListByMember は、メンバーのキャンセル待ちを、希望の開始の早い順(同時刻は ID 順)で返す。
func (r *WaitlistRepository) ListByMember(ctx context.Context, circleID, memberID string) ([]entity.WaitlistEntry, error) {
	return r.list(ctx, `WHERE circle_id = $1 AND member_id = $2 ORDER BY start_at, id`, circleID, memberID)
}

func (r *WaitlistRepository) list(ctx context.Context, whereAndOrder string, args ...any) ([]entity.WaitlistEntry, error) {
	rows, err := r.db.Query(ctx, `SELECT `+waitlistColumns+` FROM car_waitlist_entries `+whereAndOrder, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []entity.WaitlistEntry
	for rows.Next() {
		w, err := scanWaitlistEntry(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, w)
	}
	return out, rows.Err()
}
