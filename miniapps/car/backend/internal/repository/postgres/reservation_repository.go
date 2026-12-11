package postgres

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/enoro/eiger-webapp/miniapps/car/backend/internal/domain"
	"github.com/enoro/eiger-webapp/miniapps/car/backend/internal/domain/entity"
	"github.com/enoro/eiger-webapp/miniapps/car/backend/internal/domain/valueobject"
)

// exclusionViolation は、排他制約(car_reservations_no_overlap)に違反したときの SQLSTATE。
const exclusionViolation = "23P01"

type ReservationRepository struct {
	db *pgxpool.Pool
}

func NewReservationRepository(db *pgxpool.Pool) *ReservationRepository {
	return &ReservationRepository{db: db}
}

const reservationColumns = `id, car_id, circle_id, member_id, start_at, end_at, status, distance_km, return_note, returned_at`

func scanReservation(row pgx.Row) (entity.Reservation, error) {
	var (
		r          entity.Reservation
		start, end time.Time
		status     string
		returnedAt *time.Time
	)
	if err := row.Scan(&r.ID, &r.CarID, &r.CircleID, &r.MemberID, &start, &end, &status, &r.DistanceKm, &r.ReturnNote, &returnedAt); err != nil {
		return entity.Reservation{}, err
	}
	period, err := valueobject.NewTimeRange(start.UTC(), end.UTC())
	if err != nil {
		return entity.Reservation{}, err
	}
	r.Period = period
	r.Status = entity.ReservationStatus(status)
	if returnedAt != nil {
		r.ReturnedAt = returnedAt.UTC()
	}
	return r, nil
}

// Save は予約を保存する(同じ ID なら更新)。時間帯が重なる場合は、DB の排他制約が拒否し、
// domain.ErrReservationConflict を返す。usecase の事前チェックをすり抜けた同時予約も、ここで防がれる。
func (r *ReservationRepository) Save(ctx context.Context, res entity.Reservation) error {
	return saveReservation(ctx, r.db, res)
}

// saveReservation は、pool でもトランザクションでも使えるように、実行元を引数で受け取る。
func saveReservation(ctx context.Context, db execer, res entity.Reservation) error {
	var returnedAt *time.Time
	if !res.ReturnedAt.IsZero() {
		t := res.ReturnedAt
		returnedAt = &t
	}
	_, err := db.Exec(ctx, `
		INSERT INTO car_reservations (`+reservationColumns+`)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
		ON CONFLICT (id) DO UPDATE SET
			car_id = EXCLUDED.car_id, circle_id = EXCLUDED.circle_id, member_id = EXCLUDED.member_id,
			start_at = EXCLUDED.start_at, end_at = EXCLUDED.end_at, status = EXCLUDED.status,
			distance_km = EXCLUDED.distance_km, return_note = EXCLUDED.return_note, returned_at = EXCLUDED.returned_at`,
		res.ID, res.CarID, res.CircleID, res.MemberID, res.Period.Start(), res.Period.End(),
		string(res.Status), res.DistanceKm, res.ReturnNote, returnedAt)
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == exclusionViolation {
		return domain.ErrReservationConflict
	}
	return err
}

func (r *ReservationRepository) FindByID(ctx context.Context, id string) (entity.Reservation, error) {
	res, err := scanReservation(r.db.QueryRow(ctx, `SELECT `+reservationColumns+` FROM car_reservations WHERE id = $1`, id))
	if errors.Is(err, pgx.ErrNoRows) {
		return entity.Reservation{}, domain.ErrNotFound
	}
	return res, err
}

// 期間と重なる条件は、[開始, 終了) の半開区間どうしの重なり(接しているだけは含まない)。
func (r *ReservationRepository) ListByCarInRange(ctx context.Context, carID string, period valueobject.TimeRange) ([]entity.Reservation, error) {
	return r.list(ctx, `WHERE car_id = $1 AND start_at < $3 AND end_at > $2`, carID, period.Start(), period.End())
}

func (r *ReservationRepository) ListByCircleInRange(ctx context.Context, circleID string, period valueobject.TimeRange) ([]entity.Reservation, error) {
	return r.list(ctx, `WHERE circle_id = $1 AND start_at < $3 AND end_at > $2`, circleID, period.Start(), period.End())
}

func (r *ReservationRepository) ListByMember(ctx context.Context, circleID, memberID string) ([]entity.Reservation, error) {
	return r.list(ctx, `WHERE circle_id = $1 AND member_id = $2`, circleID, memberID)
}

// list は、条件に合う予約を、開始の早い順(同時刻は ID 順)で返す。
func (r *ReservationRepository) list(ctx context.Context, where string, args ...any) ([]entity.Reservation, error) {
	rows, err := r.db.Query(ctx, `SELECT `+reservationColumns+` FROM car_reservations `+where+` ORDER BY start_at, id`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []entity.Reservation
	for rows.Next() {
		res, err := scanReservation(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, res)
	}
	return out, rows.Err()
}
