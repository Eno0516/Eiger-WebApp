package memory

import (
	"context"

	"github.com/enoro/eiger-webapp/miniapps/car/backend/internal/domain/entity"
)

// ReturnRecorder は、返却と駐車場所を、同じ保存先(memory の repository)にまとめて保存する。
// memory には、保存の途中で失敗する要因がないため、トランザクションは持たない。
type ReturnRecorder struct {
	reservations *ReservationRepository
	locations    *LocationReportRepository
}

func NewReturnRecorder(reservations *ReservationRepository, locations *LocationReportRepository) *ReturnRecorder {
	return &ReturnRecorder{reservations: reservations, locations: locations}
}

func (r *ReturnRecorder) RecordReturn(ctx context.Context, returned entity.Reservation, parking *entity.LocationReport) error {
	if err := r.reservations.Save(ctx, returned); err != nil {
		return err
	}
	if parking != nil {
		return r.locations.Save(ctx, *parking)
	}
	return nil
}
