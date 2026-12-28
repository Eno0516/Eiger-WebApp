package reservation

import (
	"context"
	"log/slog"
	"time"

	"github.com/enoro/eiger-webapp/miniapps/car/backend/internal/domain/entity"
	"github.com/enoro/eiger-webapp/miniapps/car/backend/internal/domain/repository"
	"github.com/enoro/eiger-webapp/miniapps/car/backend/internal/domain/valueobject"
	"github.com/enoro/eiger-webapp/miniapps/car/backend/internal/usecase/port"
)

// freedNotifier は、予約が時間帯を手放したとき(キャンセル・日時変更)に、空きが出たキャンセル待ちの人へ知らせる。
// 誰に知らせるかの判定は domain/service が持ち、ここではその材料(キャンセル待ち・予約)を集めて、通知を送る。
type freedNotifier struct {
	cars         repository.CarRepository
	reservations repository.ReservationRepository
	waitlist     repository.WaitlistRepository
	notifier     port.WaitlistNotifier
}

// pickWaiters は、キャンセル待ちと、いまの予約から、知らせる相手を選ぶ(domain/service の判定を渡す)。
type pickWaiters func(waitlist []entity.WaitlistEntry, reservations []entity.Reservation) []entity.WaitlistEntry

// notify は、予約 reservationID が車 carID の時間帯 released を手放したあと(保存のあと)に呼ぶ。
// 通知は付随的なもので、準備や送信に失敗しても、呼び出し元の処理は成功のままにする(失敗はログに残す)。
func (n freedNotifier) notify(ctx context.Context, reservationID, carID string, released valueobject.TimeRange, pick pickWaiters) {
	if err := n.send(ctx, carID, released, pick); err != nil {
		slog.WarnContext(ctx, "車の予約: キャンセル待ちへの通知の準備に失敗", "error", err, "reservation_id", reservationID)
	}
}

func (n freedNotifier) send(ctx context.Context, carID string, released valueobject.TimeRange, pick pickWaiters) error {
	waitlist, err := n.waitlist.ListByCarInRange(ctx, carID, released)
	if err != nil {
		return err
	}
	span, ok := waitingSpan(waitlist)
	if !ok {
		return nil
	}
	// キャンセル待ちの希望の時間帯が、ほかの予約でまだ押さえられていないかを見るため、希望の時間帯全体の予約を取る。
	reservations, err := n.reservations.ListByCarInRange(ctx, carID, span)
	if err != nil {
		return err
	}
	targets := pick(waitlist, reservations)
	if len(targets) == 0 {
		return nil
	}
	car, err := n.cars.FindByID(ctx, carID)
	if err != nil {
		return err
	}
	for _, w := range targets {
		n.notifier.NotifyFreed(ctx, port.FreedNotice{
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
