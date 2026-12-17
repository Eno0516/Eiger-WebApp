package entity_test

import (
	"errors"
	"testing"

	"github.com/enoro/eiger-webapp/miniapps/car/backend/internal/domain"
	"github.com/enoro/eiger-webapp/miniapps/car/backend/internal/domain/entity"
)

// reservedBy は、car-1 を memberID が startH〜endH 時間後に予約した状態を作る。
func reservedBy(t *testing.T, id, memberID string, startH, endH int) entity.Reservation {
	t.Helper()
	r, err := entity.NewReservation(id, availableCar(), memberID, period(t, startH, endH), nil, now)
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func TestNewWaitlistEntry(t *testing.T) {
	t.Run("先に別の人の予約が入っている時間帯には、キャンセル待ちを申請でき、先に予約している予約が返る", func(t *testing.T) {
		holder := reservedBy(t, "res-1", "member-2", 2, 4)
		w, blocking, err := entity.NewWaitlistEntry("wait-1", availableCar(), "member-1", period(t, 3, 5), []entity.Reservation{holder}, nil, now)
		if err != nil {
			t.Fatalf("申請できるはず: %v", err)
		}
		if w.ID != "wait-1" || w.CarID != "car-1" || w.CircleID != "circle-1" || w.MemberID != "member-1" || w.Status != entity.WaitlistWaiting || !w.CreatedAt.Equal(now) {
			t.Errorf("キャンセル待ちの内容が想定と違う: %+v", w)
		}
		if len(blocking) != 1 || blocking[0].ID != "res-1" {
			t.Errorf("先に予約している予約 res-1 が返るはず: %+v", blocking)
		}
	})

	t.Run("申請した時間帯に複数の予約が重なっていれば、そのすべてが返る", func(t *testing.T) {
		a := reservedBy(t, "res-1", "member-2", 2, 4)
		b := reservedBy(t, "res-2", "member-3", 4, 6)
		_, blocking, err := entity.NewWaitlistEntry("wait-1", availableCar(), "member-1", period(t, 3, 5), []entity.Reservation{a, b}, nil, now)
		if err != nil {
			t.Fatalf("申請できるはず: %v", err)
		}
		if len(blocking) != 2 {
			t.Errorf("2 件の予約が返るはず: %+v", blocking)
		}
	})

	t.Run("利用中の予約にも、キャンセル待ちを申請できる", func(t *testing.T) {
		holder := reservedBy(t, "res-1", "member-2", 2, 4)
		if err := holder.Start("member-2"); err != nil {
			t.Fatal(err)
		}
		if _, _, err := entity.NewWaitlistEntry("wait-1", availableCar(), "member-1", period(t, 3, 5), []entity.Reservation{holder}, nil, now); err != nil {
			t.Errorf("申請できるはず: %v", err)
		}
	})

	t.Run("重なる予約がない(空いている)時間帯には、キャンセル待ちではなく予約してもらう", func(t *testing.T) {
		cancelled := reservedBy(t, "res-1", "member-2", 2, 4)
		if err := cancelled.Cancel("member-2"); err != nil {
			t.Fatal(err)
		}
		_, _, err := entity.NewWaitlistEntry("wait-1", availableCar(), "member-1", period(t, 3, 5), []entity.Reservation{cancelled}, nil, now)
		if !errors.Is(err, domain.ErrNoConflict) {
			t.Errorf("ErrNoConflict を期待: %v", err)
		}
	})

	t.Run("自分の予約と重なる時間帯には、キャンセル待ちを申請できない", func(t *testing.T) {
		own := reservedBy(t, "res-1", "member-1", 2, 4)
		_, _, err := entity.NewWaitlistEntry("wait-1", availableCar(), "member-1", period(t, 3, 5), []entity.Reservation{own}, nil, now)
		if !errors.Is(err, domain.ErrOwnReservation) {
			t.Errorf("ErrOwnReservation を期待: %v", err)
		}
	})

	t.Run("同じ車の重なる時間帯に、同じ人が二重にキャンセル待ちを申請することはできない", func(t *testing.T) {
		holder := reservedBy(t, "res-1", "member-2", 2, 4)
		first, _, err := entity.NewWaitlistEntry("wait-1", availableCar(), "member-1", period(t, 3, 5), []entity.Reservation{holder}, nil, now)
		if err != nil {
			t.Fatal(err)
		}
		_, _, err = entity.NewWaitlistEntry("wait-2", availableCar(), "member-1", period(t, 2, 4), []entity.Reservation{holder}, []entity.WaitlistEntry{first}, now)
		if !errors.Is(err, domain.ErrAlreadyWaitlisted) {
			t.Errorf("ErrAlreadyWaitlisted を期待: %v", err)
		}
	})

	t.Run("取り下げたキャンセル待ちと同じ時間帯には、もう一度申請できる", func(t *testing.T) {
		holder := reservedBy(t, "res-1", "member-2", 2, 4)
		first := waitingBy(t, "wait-1", "member-1", 3, 5)
		if err := first.Withdraw("member-1"); err != nil {
			t.Fatal(err)
		}
		if _, _, err := entity.NewWaitlistEntry("wait-2", availableCar(), "member-1", period(t, 3, 5), []entity.Reservation{holder}, []entity.WaitlistEntry{first}, now); err != nil {
			t.Errorf("申請できるはず: %v", err)
		}
	})

	t.Run("別の人が先にキャンセル待ちしていても、申請できる", func(t *testing.T) {
		holder := reservedBy(t, "res-1", "member-2", 2, 4)
		other, _, err := entity.NewWaitlistEntry("wait-1", availableCar(), "member-3", period(t, 3, 5), []entity.Reservation{holder}, nil, now)
		if err != nil {
			t.Fatal(err)
		}
		if _, _, err := entity.NewWaitlistEntry("wait-2", availableCar(), "member-1", period(t, 3, 5), []entity.Reservation{holder}, []entity.WaitlistEntry{other}, now); err != nil {
			t.Errorf("申請できるはず: %v", err)
		}
	})

	t.Run("現在時刻より前から始まる時間帯には、申請できない", func(t *testing.T) {
		holder := reservedBy(t, "res-1", "member-2", 2, 4)
		_, _, err := entity.NewWaitlistEntry("wait-1", availableCar(), "member-1", period(t, -1, 3), []entity.Reservation{holder}, nil, now)
		if !errors.Is(err, domain.ErrPastPeriod) {
			t.Errorf("ErrPastPeriod を期待: %v", err)
		}
	})

	t.Run("利用できない車には、申請できない", func(t *testing.T) {
		car := availableCar()
		car.Available = false
		holder := reservedBy(t, "res-1", "member-2", 2, 4)
		_, _, err := entity.NewWaitlistEntry("wait-1", car, "member-1", period(t, 3, 5), []entity.Reservation{holder}, nil, now)
		if !errors.Is(err, domain.ErrCarUnavailable) {
			t.Errorf("ErrCarUnavailable を期待: %v", err)
		}
	})
}

// waitingBy は、memberID が car-1 の startH〜endH 時間後にキャンセル待ちしている状態を作る
// (member-9 の予約 res-blocker が 0〜24 時間後を押さえている前提で申請したもの)。
func waitingBy(t *testing.T, id, memberID string, startH, endH int) entity.WaitlistEntry {
	t.Helper()
	blocker := reservedBy(t, "res-blocker", "member-9", 0, 24)
	w, _, err := entity.NewWaitlistEntry(id, availableCar(), memberID, period(t, startH, endH), []entity.Reservation{blocker}, nil, now)
	if err != nil {
		t.Fatal(err)
	}
	return w
}

func TestWaitlistEntry_Withdraw(t *testing.T) {
	t.Run("申請した本人は取り下げられ、状態は withdrawn になる", func(t *testing.T) {
		w := waitingBy(t, "wait-1", "member-1", 3, 5)
		if err := w.Withdraw("member-1"); err != nil {
			t.Fatalf("取り下げられるはず: %v", err)
		}
		if w.Status != entity.WaitlistWithdrawn {
			t.Errorf("状態は withdrawn のはず: %v", w.Status)
		}
	})

	t.Run("本人以外は取り下げられない", func(t *testing.T) {
		w := waitingBy(t, "wait-1", "member-1", 3, 5)
		if err := w.Withdraw("member-2"); !errors.Is(err, domain.ErrNotOwner) {
			t.Errorf("ErrNotOwner を期待: %v", err)
		}
	})

	t.Run("取り下げ済みのものは、もう一度取り下げられない", func(t *testing.T) {
		w := waitingBy(t, "wait-1", "member-1", 3, 5)
		_ = w.Withdraw("member-1")
		if err := w.Withdraw("member-1"); !errors.Is(err, domain.ErrInvalidStatus) {
			t.Errorf("ErrInvalidStatus を期待: %v", err)
		}
	})
}

func TestWaitersToNotifyOnCancel(t *testing.T) {
	// cancelled は、member-2 の予約 res-1(2〜4 時間後)をキャンセルした状態を作る。
	cancelled := func(t *testing.T) entity.Reservation {
		t.Helper()
		r := reservedBy(t, "res-1", "member-2", 2, 4)
		if err := r.Cancel("member-2"); err != nil {
			t.Fatal(err)
		}
		return r
	}
	ids := func(ws []entity.WaitlistEntry) []string {
		out := []string{}
		for _, w := range ws {
			out = append(out, w.ID)
		}
		return out
	}

	t.Run("キャンセルで希望の時間帯が空いたキャンセル待ちが、知らせる対象になる", func(t *testing.T) {
		c := cancelled(t)
		w := waitingBy(t, "wait-1", "member-1", 3, 4)
		got := entity.WaitersToNotifyOnCancel(c, []entity.WaitlistEntry{w}, []entity.Reservation{c})
		if len(got) != 1 || got[0].ID != "wait-1" {
			t.Errorf("wait-1 が対象のはず: %v", ids(got))
		}
	})

	t.Run("希望の時間帯が、まだ別の予約で一部でも押さえられていれば、対象にしない", func(t *testing.T) {
		c := cancelled(t)
		other := reservedBy(t, "res-2", "member-3", 4, 6)
		w := waitingBy(t, "wait-1", "member-1", 3, 5)
		got := entity.WaitersToNotifyOnCancel(c, []entity.WaitlistEntry{w}, []entity.Reservation{c, other})
		if len(got) != 0 {
			t.Errorf("対象はないはず: %v", ids(got))
		}
	})

	t.Run("キャンセルされた予約と時間帯が重ならないキャンセル待ちは、対象にしない", func(t *testing.T) {
		c := cancelled(t)
		w := waitingBy(t, "wait-1", "member-1", 6, 8)
		got := entity.WaitersToNotifyOnCancel(c, []entity.WaitlistEntry{w}, []entity.Reservation{c})
		if len(got) != 0 {
			t.Errorf("対象はないはず: %v", ids(got))
		}
	})

	t.Run("取り下げ済みのキャンセル待ちは、対象にしない", func(t *testing.T) {
		c := cancelled(t)
		w := waitingBy(t, "wait-1", "member-1", 3, 4)
		_ = w.Withdraw("member-1")
		got := entity.WaitersToNotifyOnCancel(c, []entity.WaitlistEntry{w}, []entity.Reservation{c})
		if len(got) != 0 {
			t.Errorf("対象はないはず: %v", ids(got))
		}
	})

	t.Run("同じ時間帯に複数人がキャンセル待ちしていれば、全員が対象になる", func(t *testing.T) {
		c := cancelled(t)
		a := waitingBy(t, "wait-1", "member-1", 3, 4)
		b := waitingBy(t, "wait-2", "member-3", 2, 3)
		got := entity.WaitersToNotifyOnCancel(c, []entity.WaitlistEntry{a, b}, []entity.Reservation{c})
		if len(got) != 2 {
			t.Errorf("2 件が対象のはず: %v", ids(got))
		}
	})
}
