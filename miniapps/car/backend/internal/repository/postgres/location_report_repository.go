package postgres

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/enoro/eiger-webapp/miniapps/car/backend/internal/domain"
	"github.com/enoro/eiger-webapp/miniapps/car/backend/internal/domain/entity"
	"github.com/enoro/eiger-webapp/miniapps/car/backend/internal/domain/valueobject"
)

type LocationReportRepository struct {
	db *pgxpool.Pool
}

func NewLocationReportRepository(db *pgxpool.Pool) *LocationReportRepository {
	return &LocationReportRepository{db: db}
}

func (r *LocationReportRepository) Save(ctx context.Context, rep entity.LocationReport) error {
	return saveLocationReport(ctx, r.db, rep)
}

func saveLocationReport(ctx context.Context, db execer, rep entity.LocationReport) error {
	_, err := db.Exec(ctx, `
		INSERT INTO car_location_reports (car_id, circle_id, reservation_id, member_id, link, note, reported_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)`,
		rep.CarID, rep.CircleID, rep.ReservationID, rep.MemberID, rep.Link.String(), rep.Note, rep.ReportedAt)
	return err
}

// LatestByCar は、申告時刻が最も新しいものを返す。同時刻なら、後から保存したもの(id が大きい方)を返す。
func (r *LocationReportRepository) LatestByCar(ctx context.Context, carID string) (entity.LocationReport, error) {
	var (
		rep  entity.LocationReport
		link string
	)
	err := r.db.QueryRow(ctx, `
		SELECT car_id, circle_id, reservation_id, member_id, link, note, reported_at
		FROM car_location_reports
		WHERE car_id = $1
		ORDER BY reported_at DESC, id DESC
		LIMIT 1`, carID).
		Scan(&rep.CarID, &rep.CircleID, &rep.ReservationID, &rep.MemberID, &link, &rep.Note, &rep.ReportedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return entity.LocationReport{}, domain.ErrNotFound
	}
	if err != nil {
		return entity.LocationReport{}, err
	}
	rep.Link, err = valueobject.NewLocationLink(link)
	if err != nil {
		return entity.LocationReport{}, err
	}
	rep.ReportedAt = rep.ReportedAt.UTC()
	return rep, nil
}
