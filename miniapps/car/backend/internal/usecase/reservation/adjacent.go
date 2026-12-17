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

// AdjacentWindow は、「前後に予約がある」とみなして通知する間隔(先の返却〜後の開始)。
const AdjacentWindow = 3 * time.Hour

// AdjacentNotifier は、予約の作成・日時変更のあとに、同じ車の前後に別の人の予約があれば、双方に知らせる。
// 文面はここで作り、送信は port.Messenger に任せる。
type AdjacentNotifier struct {
	reservations repository.ReservationRepository
	names        membership.NameResolver
	grades       membership.GradeResolver
	messenger    port.Messenger
}

func NewAdjacentNotifier(
	reservations repository.ReservationRepository,
	names membership.NameResolver,
	grades membership.GradeResolver,
	messenger port.Messenger,
) *AdjacentNotifier {
	return &AdjacentNotifier{reservations: reservations, names: names, grades: grades, messenger: messenger}
}

// Notify は、新しい(または日時を直した)予約 res の直前・直後(AdjacentWindow 以内)に別の人の予約があれば、双方に知らせる。
// 探すのは付随的な処理なので、失敗しても呼び出し元は成功のままにする。
func (n *AdjacentNotifier) Notify(ctx context.Context, car entity.Car, res entity.Reservation) {
	// 期間の重なりは半開区間なので、ちょうど AdjacentWindow だけ離れた予約を拾えるよう、少し広げて取る。
	// 3 時間以内かどうかの判定は、AdjacentReservations が行う。
	margin := AdjacentWindow + time.Minute
	around, err := valueobject.NewTimeRange(res.Period.Start().Add(-margin), res.Period.End().Add(margin))
	if err != nil {
		return
	}
	others, err := n.reservations.ListByCarInRange(ctx, car.ID, around)
	if err != nil {
		return
	}
	prev, next := entity.AdjacentReservations(res, others, AdjacentWindow)
	if prev != nil {
		n.notifyPair(ctx, car, *prev, res)
	}
	if next != nil {
		n.notifyPair(ctx, car, res, *next)
	}
}

// notifyPair は、先に借りる人(first)と次に借りる人(second)の双方に、相手の名前・学年・時間を知らせる。同じ人どうしなら何もしない。
func (n *AdjacentNotifier) notifyPair(ctx context.Context, car entity.Car, first, second entity.Reservation) {
	if first.MemberID == second.MemberID {
		return
	}
	n.messenger.Send(ctx, first.MemberID, n.message(ctx, car, second, true))
	n.messenger.Send(ctx, second.MemberID, n.message(ctx, car, first, false))
}

// message は、other(相手の予約)を知らせる文面。名前・学年が引けなければ、その部分は空にする。
func (n *AdjacentNotifier) message(ctx context.Context, car entity.Car, other entity.Reservation, otherIsNext bool) string {
	ids := []string{other.MemberID}
	names, _ := n.names.DisplayNames(ctx, ids)
	grades, _ := n.grades.Grades(ctx, ids)
	return adjacentText(car.Name, names[other.MemberID], grades[other.MemberID], otherIsNext, other.Period.Start(), other.Period.End())
}
