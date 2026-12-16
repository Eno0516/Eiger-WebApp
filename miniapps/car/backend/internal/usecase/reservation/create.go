// Package reservation は、予約に関する usecase。
// ルール(重複禁止・本人のみ操作など)は domain が持ち、ここでは「取得 → ルールの呼び出し → 保存」の流れと、
// 外部の情報が要る判断(サークルのメンバーか)を担う。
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

type CreateInput struct {
	CarID    string
	MemberID string
	Start    time.Time
	End      time.Time
}

type CreateUseCase struct {
	cars         repository.CarRepository
	reservations repository.ReservationRepository
	members      membership.Directory
	clock        port.Clock
	ids          port.IDGenerator
	notifier     port.AdjacentNotifier
}

// AdjacentWindow は、「前後に予約がある」とみなして通知する間隔(先の返却〜後の開始)。
const AdjacentWindow = 3 * time.Hour

func NewCreate(
	cars repository.CarRepository,
	reservations repository.ReservationRepository,
	members membership.Directory,
	clock port.Clock,
	ids port.IDGenerator,
	notifier port.AdjacentNotifier,
) *CreateUseCase {
	return &CreateUseCase{cars: cars, reservations: reservations, members: members, clock: clock, ids: ids, notifier: notifier}
}

// Execute は車を予約する。事前チェックをすり抜けた同時予約は、Save が ErrReservationConflict で弾く。
func (uc *CreateUseCase) Execute(ctx context.Context, in CreateInput) (entity.Reservation, error) {
	car, err := uc.cars.FindByID(ctx, in.CarID)
	if err != nil {
		return entity.Reservation{}, err
	}
	if err := membership.Require(ctx, uc.members, car.CircleID, in.MemberID); err != nil {
		return entity.Reservation{}, err
	}
	period, err := valueobject.NewTimeRange(in.Start, in.End)
	if err != nil {
		return entity.Reservation{}, err
	}
	existing, err := uc.reservations.ListByCarInRange(ctx, car.ID, period)
	if err != nil {
		return entity.Reservation{}, err
	}
	res, err := entity.NewReservation(uc.ids.NewID(), car, in.MemberID, period, existing, uc.clock.Now())
	if err != nil {
		return entity.Reservation{}, err
	}
	if err := uc.reservations.Save(ctx, res); err != nil {
		return entity.Reservation{}, err
	}
	notifyAdjacent(ctx, uc.reservations, uc.notifier, car, res)
	return res, nil
}

// notifyAdjacent は、新しい(または日時を直した)予約の直前・直後(AdjacentWindow 以内)に別の人の予約があれば、双方に知らせる。
// 探すのは付随的な処理なので、失敗しても予約は成功のままにする。
func notifyAdjacent(ctx context.Context, reservations repository.ReservationRepository, notifier port.AdjacentNotifier, car entity.Car, res entity.Reservation) {
	around, err := valueobject.NewTimeRange(res.Period.Start().Add(-AdjacentWindow), res.Period.End().Add(AdjacentWindow))
	if err != nil {
		return
	}
	others, err := reservations.ListByCarInRange(ctx, car.ID, around)
	if err != nil {
		return
	}
	prev, next := entity.AdjacentReservations(res, others, AdjacentWindow)
	if prev != nil {
		notifyPair(ctx, notifier, car, *prev, res)
	}
	if next != nil {
		notifyPair(ctx, notifier, car, res, *next)
	}
}

// notifyPair は、先に借りる人(first)と次に借りる人(second)の双方に、相手の情報を知らせる。同じ人どうしなら何もしない。
func notifyPair(ctx context.Context, notifier port.AdjacentNotifier, car entity.Car, first, second entity.Reservation) {
	if first.MemberID == second.MemberID {
		return
	}
	notifier.NotifyAdjacent(ctx, port.AdjacentNotice{
		CarName: car.Name, RecipientID: first.MemberID, OtherID: second.MemberID, OtherIsNext: true,
		OtherStart: second.Period.Start(), OtherEnd: second.Period.End(),
	})
	notifier.NotifyAdjacent(ctx, port.AdjacentNotice{
		CarName: car.Name, RecipientID: second.MemberID, OtherID: first.MemberID, OtherIsNext: false,
		OtherStart: first.Period.Start(), OtherEnd: first.Period.End(),
	})
}
