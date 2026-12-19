package reservation

import (
	"context"
	"log/slog"
	"time"

	"github.com/enoro/eiger-webapp/miniapps/car/backend/internal/domain/entity"
	"github.com/enoro/eiger-webapp/miniapps/car/backend/internal/domain/repository"
	"github.com/enoro/eiger-webapp/miniapps/car/backend/internal/domain/service"
	"github.com/enoro/eiger-webapp/miniapps/car/backend/internal/domain/valueobject"
	"github.com/enoro/eiger-webapp/miniapps/car/backend/internal/usecase/membership"
	"github.com/enoro/eiger-webapp/miniapps/car/backend/internal/usecase/port"
)

// transition は、予約を取得し、メンバーであることを確認し、ルール(apply)を適用して保存する、共通の流れ。
func transition(
	ctx context.Context,
	reservations repository.ReservationRepository,
	members membership.Directory,
	reservationID, memberID string,
	apply func(*entity.Reservation) error,
) (entity.Reservation, error) {
	res, err := reservations.FindByID(ctx, reservationID)
	if err != nil {
		return entity.Reservation{}, err
	}
	if err := membership.Require(ctx, members, res.CircleID, memberID); err != nil {
		return entity.Reservation{}, err
	}
	if err := apply(&res); err != nil {
		return entity.Reservation{}, err
	}
	if err := reservations.Save(ctx, res); err != nil {
		return entity.Reservation{}, err
	}
	return res, nil
}

type CancelInput struct {
	ReservationID string
	MemberID      string
}

type CancelUseCase struct {
	cars         repository.CarRepository
	reservations repository.ReservationRepository
	waitlist     repository.WaitlistRepository
	members      membership.Directory
	notifier     port.WaitlistNotifier
}

func NewCancel(
	cars repository.CarRepository,
	reservations repository.ReservationRepository,
	waitlist repository.WaitlistRepository,
	members membership.Directory,
	notifier port.WaitlistNotifier,
) *CancelUseCase {
	return &CancelUseCase{cars: cars, reservations: reservations, waitlist: waitlist, members: members, notifier: notifier}
}

// Execute は予約をキャンセルする。キャンセルで希望の時間帯が空いたキャンセル待ちの人に、空きが出たことを通知する。
// 通知は付随的なもので、通知の準備や送信に失敗しても、キャンセルそのものは成功させる。
func (uc *CancelUseCase) Execute(ctx context.Context, in CancelInput) (entity.Reservation, error) {
	res, err := transition(ctx, uc.reservations, uc.members, in.ReservationID, in.MemberID,
		func(r *entity.Reservation) error { return r.Cancel(in.MemberID) })
	if err != nil {
		return entity.Reservation{}, err
	}
	if err := uc.notifyWaiters(ctx, res); err != nil {
		slog.WarnContext(ctx, "車の予約: キャンセル待ちへの通知の準備に失敗", "error", err, "reservation_id", res.ID)
	}
	return res, nil
}

func (uc *CancelUseCase) notifyWaiters(ctx context.Context, cancelled entity.Reservation) error {
	waitlist, err := uc.waitlist.ListByCarInRange(ctx, cancelled.CarID, cancelled.Period)
	if err != nil {
		return err
	}
	span, ok := waitingSpan(waitlist)
	if !ok {
		return nil
	}
	// キャンセル待ちの希望の時間帯が、ほかの予約でまだ押さえられていないかを見るため、希望の時間帯全体の予約を取る。
	reservations, err := uc.reservations.ListByCarInRange(ctx, cancelled.CarID, span)
	if err != nil {
		return err
	}
	targets := service.WaitersToNotifyOnCancel(cancelled, waitlist, reservations)
	if len(targets) == 0 {
		return nil
	}
	car, err := uc.cars.FindByID(ctx, cancelled.CarID)
	if err != nil {
		return err
	}
	for _, w := range targets {
		uc.notifier.NotifyFreed(ctx, port.FreedNotice{
			WaiterMemberID: w.MemberID,
			CarName:        car.Name,
			Start:          w.Period.Start(),
			End:            w.Period.End(),
		})
	}
	return nil
}

// waitingSpan は、キャンセル待ち中の申請の希望の時間帯を、すべて含む期間を返す。キャンセル待ち中がなければ ok=false。
func waitingSpan(waitlist []entity.WaitlistEntry) (valueobject.TimeRange, bool) {
	var start, end time.Time
	found := false
	for _, w := range waitlist {
		if w.Status != entity.WaitlistWaiting {
			continue
		}
		if !found || w.Period.Start().Before(start) {
			start = w.Period.Start()
		}
		if !found || w.Period.End().After(end) {
			end = w.Period.End()
		}
		found = true
	}
	if !found {
		return valueobject.TimeRange{}, false
	}
	span, err := valueobject.NewTimeRange(start, end)
	return span, err == nil
}

type StartInput struct {
	ReservationID string
	MemberID      string
}

type StartUseCase struct {
	reservations repository.ReservationRepository
	members      membership.Directory
}

func NewStart(reservations repository.ReservationRepository, members membership.Directory) *StartUseCase {
	return &StartUseCase{reservations: reservations, members: members}
}

func (uc *StartUseCase) Execute(ctx context.Context, in StartInput) (entity.Reservation, error) {
	return transition(ctx, uc.reservations, uc.members, in.ReservationID, in.MemberID,
		func(r *entity.Reservation) error { return r.Start(in.MemberID) })
}
