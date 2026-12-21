package reservation

import (
	"context"

	"github.com/enoro/eiger-webapp/miniapps/car/backend/internal/domain/entity"
	"github.com/enoro/eiger-webapp/miniapps/car/backend/internal/domain/repository"
	"github.com/enoro/eiger-webapp/miniapps/car/backend/internal/domain/service"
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
	reservations repository.ReservationRepository
	members      membership.Directory
	freed        freedNotifier
}

func NewCancel(
	cars repository.CarRepository,
	reservations repository.ReservationRepository,
	waitlist repository.WaitlistRepository,
	members membership.Directory,
	notifier port.WaitlistNotifier,
) *CancelUseCase {
	return &CancelUseCase{
		reservations: reservations,
		members:      members,
		freed:        freedNotifier{cars: cars, reservations: reservations, waitlist: waitlist, notifier: notifier},
	}
}

// Execute は予約をキャンセルする。キャンセルで希望の時間帯が空いたキャンセル待ちの人に、空きが出たことを通知する。
// 通知は付随的なもので、通知の準備や送信に失敗しても、キャンセルそのものは成功させる。
func (uc *CancelUseCase) Execute(ctx context.Context, in CancelInput) (entity.Reservation, error) {
	res, err := transition(ctx, uc.reservations, uc.members, in.ReservationID, in.MemberID,
		func(r *entity.Reservation) error { return r.Cancel(in.MemberID) })
	if err != nil {
		return entity.Reservation{}, err
	}
	uc.freed.notify(ctx, res.ID, res.CarID, res.Period, func(waitlist []entity.WaitlistEntry, reservations []entity.Reservation) []entity.WaitlistEntry {
		return service.WaitersToNotifyOnCancel(res, waitlist, reservations)
	})
	return res, nil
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
