// Package postgres は、repository の PostgreSQL 実装。
// 振る舞いは memory 実装と同じ契約テスト(internal/repository/repotest)で揃えている。
package postgres

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/enoro/eiger-webapp/miniapps/car/backend/internal/domain"
	"github.com/enoro/eiger-webapp/miniapps/car/backend/internal/domain/entity"
)

type CarRepository struct {
	db *pgxpool.Pool
}

func NewCarRepository(db *pgxpool.Pool) *CarRepository {
	return &CarRepository{db: db}
}

const carColumns = `id, circle_id, name, plate_number, available`

func scanCar(row pgx.Row) (entity.Car, error) {
	var c entity.Car
	err := row.Scan(&c.ID, &c.CircleID, &c.Name, &c.PlateNumber, &c.Available)
	return c, err
}

func (r *CarRepository) FindByID(ctx context.Context, id string) (entity.Car, error) {
	c, err := scanCar(r.db.QueryRow(ctx, `SELECT `+carColumns+` FROM car_cars WHERE id = $1`, id))
	if errors.Is(err, pgx.ErrNoRows) {
		return entity.Car{}, domain.ErrNotFound
	}
	return c, err
}

func (r *CarRepository) ListByCircle(ctx context.Context, circleID string) ([]entity.Car, error) {
	rows, err := r.db.Query(ctx, `SELECT `+carColumns+` FROM car_cars WHERE circle_id = $1 ORDER BY id`, circleID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []entity.Car
	for rows.Next() {
		c, err := scanCar(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

func (r *CarRepository) Save(ctx context.Context, c entity.Car) error {
	_, err := r.db.Exec(ctx, `
		INSERT INTO car_cars (id, circle_id, name, plate_number, available)
		VALUES ($1, $2, $3, $4, $5)
		ON CONFLICT (id) DO UPDATE SET
			circle_id = EXCLUDED.circle_id, name = EXCLUDED.name,
			plate_number = EXCLUDED.plate_number, available = EXCLUDED.available`,
		c.ID, c.CircleID, c.Name, c.PlateNumber, c.Available)
	return err
}
