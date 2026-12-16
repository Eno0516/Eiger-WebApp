package reservation

import (
	"context"
	"time"

	"github.com/enoro/eiger-webapp/miniapps/car/backend/internal/domain/entity"
	"github.com/enoro/eiger-webapp/miniapps/car/backend/internal/domain/repository"
	"github.com/enoro/eiger-webapp/miniapps/car/backend/internal/domain/valueobject"
	"github.com/enoro/eiger-webapp/miniapps/car/backend/internal/usecase/membership"
	"github.com/enoro/eiger-webapp/miniapps/car/backend/internal/usecase/port"
)

type RescheduleInput struct {
	ReservationID string
	MemberID      string
	Start         time.Time
	End           time.Time
}

type RescheduleUseCase struct {
	cars         repository.CarRepository
	reservations repository.ReservationRepository
	members      membership.Directory
	clock        port.Clock
	notifier     port.AdjacentNotifier
}

func NewReschedule(
	cars repository.CarRepository,
	reservations repository.ReservationRepository,
	members membership.Directory,
	clock port.Clock,
	notifier port.AdjacentNotifier,
) *RescheduleUseCase {
	return &RescheduleUseCase{cars: cars, reservations: reservations, members: members, clock: clock, notifier: notifier}
}

// Execute は、予約済みの予約の日時を直す。直したあとの日時の前後に別の予約があれば、双方に知らせる。
// 事前チェックをすり抜けた同時の予約は、Save が ErrReservationConflict で弾く。
func (uc *RescheduleUseCase) Execute(ctx context.Context, in RescheduleInput) (entity.Reservation, error) {
	res, err := uc.reservations.FindByID(ctx, in.ReservationID)
	if err != nil {
		return entity.Reservation{}, err
	}
	if err := membership.Require(ctx, uc.members, res.CircleID, in.MemberID); err != nil {
		return entity.Reservation{}, err
	}
	period, err := valueobject.NewTimeRange(in.Start, in.End)
	if err != nil {
		return entity.Reservation{}, err
	}
	existing, err := uc.reservations.ListByCarInRange(ctx, res.CarID, period)
	if err != nil {
		return entity.Reservation{}, err
	}
	if err := res.Reschedule(in.MemberID, period, existing, uc.clock.Now()); err != nil {
		return entity.Reservation{}, err
	}
	if err := uc.reservations.Save(ctx, res); err != nil {
		return entity.Reservation{}, err
	}
	if car, err := uc.cars.FindByID(ctx, res.CarID); err == nil {
		notifyAdjacent(ctx, uc.reservations, uc.notifier, car, res)
	}
	return res, nil
}
