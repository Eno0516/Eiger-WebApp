package postgres

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/enoro/eiger-webapp/miniapps/car/backend/internal/domain/entity"
)

// execer は、pool とトランザクションの、どちらにも共通する「SQL を実行する」部分。
type execer interface {
	Exec(ctx context.Context, sql string, arguments ...any) (pgconn.CommandTag, error)
}

type ReturnRecorder struct {
	db *pgxpool.Pool
}

func NewReturnRecorder(db *pgxpool.Pool) *ReturnRecorder {
	return &ReturnRecorder{db: db}
}

// RecordReturn は、返却の更新と、駐車場所の保存を、1 つのトランザクションで行う。
// どちらかが失敗したら、もう一方も取り消される。
func (r *ReturnRecorder) RecordReturn(ctx context.Context, returned entity.Reservation, parking *entity.LocationReport) error {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return err
	}
	// Commit 済みなら ErrTxClosed になるだけなので無視する。それ以外は、ここで取り消される。
	defer func() {
		if err := tx.Rollback(ctx); err != nil && !errors.Is(err, pgx.ErrTxClosed) {
			_ = err
		}
	}()

	if err := saveReservation(ctx, tx, returned); err != nil {
		return err
	}
	if parking != nil {
		if err := saveLocationReport(ctx, tx, *parking); err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}
