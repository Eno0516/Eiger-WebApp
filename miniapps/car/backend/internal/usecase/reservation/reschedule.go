package reservation

import (
	"context"
	"time"

	"github.com/enoro/eiger-webapp/miniapps/car/backend/internal/domain/entity"
	"github.com/enoro/eiger-webapp/miniapps/car/backend/internal/domain/repository"
	"github.com/enoro/eiger-webapp/miniapps/car/backend/internal/domain/service"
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
	adjacent     *AdjacentNotifier
	freed        freedNotifier
}

func NewReschedule(
	cars repository.CarRepository,
	reservations repository.ReservationRepository,
	waitlist repository.WaitlistRepository,
	members membership.Directory,
	clock port.Clock,
	adjacent *AdjacentNotifier,
	notifier port.WaitlistNotifier,
) *RescheduleUseCase {
	return &RescheduleUseCase{
		cars: cars, reservations: reservations, members: members, clock: clock, adjacent: adjacent,
		freed: freedNotifier{cars: cars, reservations: reservations, waitlist: waitlist, notifier: notifier},
	}
}

// Execute は、予約済みの予約の日時を直す。直したあとの日時の前後に別の予約があれば、双方に知らせる。
// 元の時間帯を手放したことで、希望の時間帯が空いたキャンセル待ちの人には、空きが出たことを知らせる。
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
	before := res
	if err := res.Reschedule(in.MemberID, period, existing, uc.clock.Now()); err != nil {
		return entity.Reservation{}, err
	}
	if err := uc.reservations.Save(ctx, res); err != nil {
		return entity.Reservation{}, err
	}
	if car, err := uc.cars.FindByID(ctx, res.CarID); err == nil {
		uc.adjacent.Notify(ctx, car, res)
	}
	uc.freed.notify(ctx, res.ID, res.CarID, before.Period, func(waitlist []entity.WaitlistEntry, reservations []entity.Reservation) []entity.WaitlistEntry {
		return service.WaitersToNotifyOnReschedule(before, res, waitlist, reservations)
	})
	return res, nil
}
