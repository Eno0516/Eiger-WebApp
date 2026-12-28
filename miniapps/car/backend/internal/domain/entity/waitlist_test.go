package entity_test

import (
	"errors"
	"testing"

	"github.com/enoro/eiger-webapp/miniapps/car/backend/internal/domain"
	"github.com/enoro/eiger-webapp/miniapps/car/backend/internal/domain/entity"
)

func TestNewWaitlistEntry(t *testing.T) {
	t.Run("車・申請者・時間帯から、キャンセル待ち中の申請を作る", func(t *testing.T) {
		w := entity.NewWaitlistEntry("wait-1", availableCar(), "member-1", period(t, 3, 5), now)
		if w.ID != "wait-1" || w.CarID != "car-1" || w.CircleID != "circle-1" || w.MemberID != "member-1" || w.Status != entity.WaitlistWaiting || !w.CreatedAt.Equal(now) {
			t.Errorf("キャンセル待ちの内容が想定と違う: %+v", w)
		}
		if !w.Period.Start().Equal(after(3)) || !w.Period.End().Equal(after(5)) {
			t.Errorf("希望の時間帯が想定と違う: %+v", w.Period)
		}
	})
}

// waitingBy は、memberID が car-1 の startH〜endH 時間後にキャンセル待ちしている状態を作る。
func waitingBy(id, memberID string, startH, endH int, t *testing.T) entity.WaitlistEntry {
	t.Helper()
	return entity.NewWaitlistEntry(id, availableCar(), memberID, period(t, startH, endH), now)
}

func TestWaitlistEntry_Withdraw(t *testing.T) {
	t.Run("申請した本人は取り下げられ、状態は withdrawn になる", func(t *testing.T) {
		w := waitingBy("wait-1", "member-1", 3, 5, t)
		if err := w.Withdraw("member-1"); err != nil {
			t.Fatalf("取り下げられるはず: %v", err)
		}
		if w.Status != entity.WaitlistWithdrawn {
			t.Errorf("状態は withdrawn のはず: %v", w.Status)
		}
	})

	t.Run("本人以外は取り下げられない", func(t *testing.T) {
		w := waitingBy("wait-1", "member-1", 3, 5, t)
		if err := w.Withdraw("member-2"); !errors.Is(err, domain.ErrNotOwner) {
			t.Errorf("ErrNotOwner を期待: %v", err)
		}
	})

	t.Run("取り下げ済みのものは、もう一度取り下げられない", func(t *testing.T) {
		w := waitingBy("wait-1", "member-1", 3, 5, t)
		_ = w.Withdraw("member-1")
		if err := w.Withdraw("member-1"); !errors.Is(err, domain.ErrInvalidStatus) {
			t.Errorf("ErrInvalidStatus を期待: %v", err)
		}
	})
}
