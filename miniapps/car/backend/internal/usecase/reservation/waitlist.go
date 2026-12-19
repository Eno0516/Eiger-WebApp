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

type WaitlistInput struct {
	CarID    string
	MemberID string
	Start    time.Time
	End      time.Time
}

type WaitlistUseCase struct {
	cars         repository.CarRepository
	reservations repository.ReservationRepository
	waitlist     repository.WaitlistRepository
	members      membership.Directory
	notifier     port.WaitlistNotifier
	clock        port.Clock
	ids          port.IDGenerator
}

func NewWaitlist(
	cars repository.CarRepository,
	reservations repository.ReservationRepository,
	waitlist repository.WaitlistRepository,
	members membership.Directory,
	notifier port.WaitlistNotifier,
	clock port.Clock,
	ids port.IDGenerator,
) *WaitlistUseCase {
	return &WaitlistUseCase{
		cars: cars, reservations: reservations, waitlist: waitlist,
		members: members, notifier: notifier, clock: clock, ids: ids,
	}
}

// Execute は、すでに予約が入っている時間帯に、キャンセル待ちを申請する。
// 保存できたら、先に予約している人に、キャンセル待ちがいることを通知する(通知の失敗は申請を失敗させない)。
func (uc *WaitlistUseCase) Execute(ctx context.Context, in WaitlistInput) (entity.WaitlistEntry, error) {
	car, err := uc.cars.FindByID(ctx, in.CarID)
	if err != nil {
		return entity.WaitlistEntry{}, err
	}
	if err := membership.Require(ctx, uc.members, car.CircleID, in.MemberID); err != nil {
		return entity.WaitlistEntry{}, err
	}
	period, err := valueobject.NewTimeRange(in.Start, in.End)
	if err != nil {
		return entity.WaitlistEntry{}, err
	}
	reservations, err := uc.reservations.ListByCarInRange(ctx, car.ID, period)
	if err != nil {
		return entity.WaitlistEntry{}, err
	}
	waitlist, err := uc.waitlist.ListByCarInRange(ctx, car.ID, period)
	if err != nil {
		return entity.WaitlistEntry{}, err
	}
	now := uc.clock.Now()
	blocking := service.BlockingReservations(car.ID, period, reservations)
	if err := service.CheckWaitlistApplication(car, in.MemberID, period, blocking, waitlist, now); err != nil {
		return entity.WaitlistEntry{}, err
	}
	entry := entity.NewWaitlistEntry(uc.ids.NewID(), car, in.MemberID, period, now)
	if err := uc.waitlist.Save(ctx, entry); err != nil {
		return entity.WaitlistEntry{}, err
	}
	for _, r := range blocking {
		uc.notifier.NotifyWaitlisted(ctx, port.WaitlistNotice{
			HolderMemberID: r.MemberID,
			CarName:        car.Name,
			Start:          r.Period.Start(),
			End:            r.Period.End(),
		})
	}
	return entry, nil
}

type WithdrawWaitlistInput struct {
	WaitlistID string
	MemberID   string
}

type WithdrawWaitlistUseCase struct {
	waitlist repository.WaitlistRepository
	members  membership.Directory
}

func NewWithdrawWaitlist(waitlist repository.WaitlistRepository, members membership.Directory) *WithdrawWaitlistUseCase {
	return &WithdrawWaitlistUseCase{waitlist: waitlist, members: members}
}

// Execute は、キャンセル待ちを取り下げる(申請した本人のみ)。
func (uc *WithdrawWaitlistUseCase) Execute(ctx context.Context, in WithdrawWaitlistInput) (entity.WaitlistEntry, error) {
	w, err := uc.waitlist.FindByID(ctx, in.WaitlistID)
	if err != nil {
		return entity.WaitlistEntry{}, err
	}
	if err := membership.Require(ctx, uc.members, w.CircleID, in.MemberID); err != nil {
		return entity.WaitlistEntry{}, err
	}
	if err := w.Withdraw(in.MemberID); err != nil {
		return entity.WaitlistEntry{}, err
	}
	if err := uc.waitlist.Save(ctx, w); err != nil {
		return entity.WaitlistEntry{}, err
	}
	return w, nil
}

type ListMyWaitlistInput struct {
	CircleID string
	MemberID string
}

type ListMyWaitlistUseCase struct {
	waitlist repository.WaitlistRepository
	members  membership.Directory
	clock    port.Clock
}

func NewListMyWaitlist(waitlist repository.WaitlistRepository, members membership.Directory, clock port.Clock) *ListMyWaitlistUseCase {
	return &ListMyWaitlistUseCase{waitlist: waitlist, members: members, clock: clock}
}

// Execute は、自分のキャンセル待ちのうち、キャンセル待ち中で、希望の時間帯がまだ終わっていないものを返す。
func (uc *ListMyWaitlistUseCase) Execute(ctx context.Context, in ListMyWaitlistInput) ([]entity.WaitlistEntry, error) {
	if err := membership.Require(ctx, uc.members, in.CircleID, in.MemberID); err != nil {
		return nil, err
	}
	all, err := uc.waitlist.ListByMember(ctx, in.CircleID, in.MemberID)
	if err != nil {
		return nil, err
	}
	now := uc.clock.Now()
	out := make([]entity.WaitlistEntry, 0, len(all))
	for _, w := range all {
		if w.Status == entity.WaitlistWaiting && w.Period.End().After(now) {
			out = append(out, w)
		}
	}
	return out, nil
}
