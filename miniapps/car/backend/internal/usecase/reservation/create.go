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
	names        membership.NameResolver
	grades       membership.GradeResolver
	messenger    port.Messenger
}

// AdjacentWindow は、「前後に予約がある」とみなして通知する間隔(先の返却〜後の開始)。
const AdjacentWindow = 3 * time.Hour

func NewCreate(
	cars repository.CarRepository,
	reservations repository.ReservationRepository,
	members membership.Directory,
	names membership.NameResolver,
	grades membership.GradeResolver,
	clock port.Clock,
	ids port.IDGenerator,
	messenger port.Messenger,
) *CreateUseCase {
	return &CreateUseCase{cars: cars, reservations: reservations, members: members, names: names, grades: grades, clock: clock, ids: ids, messenger: messenger}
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
	uc.notifyAdjacent(ctx, car, res)
	return res, nil
}

// notifyAdjacent は、新しい予約の直前・直後(AdjacentWindow 以内)に別の人の予約があれば、双方に知らせる。
// 探すのは付随的な処理なので、失敗しても予約は成功のままにする。
func (uc *CreateUseCase) notifyAdjacent(ctx context.Context, car entity.Car, res entity.Reservation) {
	// 期間の重なりは半開区間なので、ちょうど AdjacentWindow だけ離れた予約を拾えるよう、少し広げて取る。
	// 3 時間以内かどうかの判定は、AdjacentReservations が行う。
	margin := AdjacentWindow + time.Minute
	around, err := valueobject.NewTimeRange(res.Period.Start().Add(-margin), res.Period.End().Add(margin))
	if err != nil {
		return
	}
	others, err := uc.reservations.ListByCarInRange(ctx, car.ID, around)
	if err != nil {
		return
	}
	prev, next := entity.AdjacentReservations(res, others, AdjacentWindow)
	if prev != nil {
		uc.notifyPair(ctx, car, *prev, res)
	}
	if next != nil {
		uc.notifyPair(ctx, car, res, *next)
	}
}

// notifyPair は、先に借りる人(first)と次に借りる人(second)の双方に、相手の名前・学年・時間を知らせる。同じ人どうしなら何もしない。
func (uc *CreateUseCase) notifyPair(ctx context.Context, car entity.Car, first, second entity.Reservation) {
	if first.MemberID == second.MemberID {
		return
	}
	uc.messenger.Send(ctx, first.MemberID, uc.adjacentMessage(ctx, car, second, true))
	uc.messenger.Send(ctx, second.MemberID, uc.adjacentMessage(ctx, car, first, false))
}

// adjacentMessage は、other(相手の予約)を知らせる文面。名前・学年が引けなければ、その部分は空にする。
func (uc *CreateUseCase) adjacentMessage(ctx context.Context, car entity.Car, other entity.Reservation, otherIsNext bool) string {
	ids := []string{other.MemberID}
	names, _ := uc.names.DisplayNames(ctx, ids)
	grades, _ := uc.grades.Grades(ctx, ids)
	return adjacentText(car.Name, names[other.MemberID], grades[other.MemberID], otherIsNext, other.Period.Start(), other.Period.End())
}
