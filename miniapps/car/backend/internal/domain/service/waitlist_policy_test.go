package service_test

import (
	"errors"
	"testing"
	"time"

	"github.com/enoro/eiger-webapp/miniapps/car/backend/internal/domain"
	"github.com/enoro/eiger-webapp/miniapps/car/backend/internal/domain/entity"
	"github.com/enoro/eiger-webapp/miniapps/car/backend/internal/domain/service"
	"github.com/enoro/eiger-webapp/miniapps/car/backend/internal/domain/valueobject"
)

var now = time.Date(2026, 12, 1, 9, 0, 0, 0, time.UTC)

func after(hours int) time.Time { return now.Add(time.Duration(hours) * time.Hour) }

func period(t *testing.T, startH, endH int) valueobject.TimeRange {
	t.Helper()
	p, err := valueobject.NewTimeRange(after(startH), after(endH))
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func availableCar() entity.Car {
	return entity.Car{ID: "car-1", CircleID: "circle-1", Name: "サークルカー", Available: true}
}

// reservedBy は、car-1 を memberID が startH〜endH 時間後に予約した状態を作る。
func reservedBy(t *testing.T, id, memberID string, startH, endH int) entity.Reservation {
	t.Helper()
	r, err := entity.NewReservation(id, availableCar(), memberID, period(t, startH, endH), nil, now)
	if err != nil {
		t.Fatal(err)
	}
	return r
}

// waitingBy は、memberID が car-1 の startH〜endH 時間後にキャンセル待ちしている状態を作る。
func waitingBy(t *testing.T, id, memberID string, startH, endH int) entity.WaitlistEntry {
	t.Helper()
	return entity.NewWaitlistEntry(id, availableCar(), memberID, period(t, startH, endH), now)
}

func TestBlockingReservations(t *testing.T) {
	resIDs := func(rs []entity.Reservation) []string {
		out := []string{}
		for _, r := range rs {
			out = append(out, r.ID)
		}
		return out
	}

	t.Run("時間帯に重なる予約が、先に予約している予約として返る", func(t *testing.T) {
		a := reservedBy(t, "res-1", "member-2", 2, 4)
		b := reservedBy(t, "res-2", "member-3", 4, 6)
		c := reservedBy(t, "res-3", "member-4", 8, 10)
		got := service.BlockingReservations("car-1", period(t, 3, 5), []entity.Reservation{a, b, c})
		if len(got) != 2 || got[0].ID != "res-1" || got[1].ID != "res-2" {
			t.Errorf("res-1 と res-2 が返るはず: %v", resIDs(got))
		}
	})

	t.Run("キャンセル済みの予約や、別の車の予約は、先に予約している予約に含めない", func(t *testing.T) {
		cancelled := reservedBy(t, "res-1", "member-2", 2, 4)
		if err := cancelled.Cancel("member-2"); err != nil {
			t.Fatal(err)
		}
		otherCar := reservedBy(t, "res-2", "member-3", 2, 4)
		otherCar.CarID = "car-2"
		got := service.BlockingReservations("car-1", period(t, 3, 5), []entity.Reservation{cancelled, otherCar})
		if len(got) != 0 {
			t.Errorf("該当はないはず: %v", resIDs(got))
		}
	})
}

func TestCheckWaitlistApplication(t *testing.T) {
	check := func(t *testing.T, car entity.Car, memberID string, startH, endH int, reservations []entity.Reservation, waitlist []entity.WaitlistEntry) error {
		t.Helper()
		p := period(t, startH, endH)
		return service.CheckWaitlistApplication(car, memberID, p, service.BlockingReservations(car.ID, p, reservations), waitlist, now)
	}

	t.Run("先に別の人の予約が入っている時間帯には、キャンセル待ちを申請できる", func(t *testing.T) {
		holder := reservedBy(t, "res-1", "member-2", 2, 4)
		if err := check(t, availableCar(), "member-1", 3, 5, []entity.Reservation{holder}, nil); err != nil {
			t.Errorf("申請できるはず: %v", err)
		}
	})

	t.Run("予約が重なっていない(空いている)時間帯には、キャンセル待ちではなく予約してもらう", func(t *testing.T) {
		cancelled := reservedBy(t, "res-1", "member-2", 2, 4)
		if err := cancelled.Cancel("member-2"); err != nil {
			t.Fatal(err)
		}
		err := check(t, availableCar(), "member-1", 3, 5, []entity.Reservation{cancelled}, nil)
		if !errors.Is(err, domain.ErrNoConflict) {
			t.Errorf("ErrNoConflict を期待: %v", err)
		}
	})

	t.Run("自分の予約と重なる時間帯には、キャンセル待ちを申請できない", func(t *testing.T) {
		own := reservedBy(t, "res-1", "member-1", 2, 4)
		err := check(t, availableCar(), "member-1", 3, 5, []entity.Reservation{own}, nil)
		if !errors.Is(err, domain.ErrOwnReservation) {
			t.Errorf("ErrOwnReservation を期待: %v", err)
		}
	})

	t.Run("利用中の予約と重なる時間帯には、キャンセル待ちを申請できない", func(t *testing.T) {
		holder := reservedBy(t, "res-1", "member-2", 2, 4)
		if err := holder.Start("member-2"); err != nil {
			t.Fatal(err)
		}
		err := check(t, availableCar(), "member-1", 3, 5, []entity.Reservation{holder}, nil)
		if !errors.Is(err, domain.ErrReservationInUse) {
			t.Errorf("ErrReservationInUse を期待: %v", err)
		}
	})

	t.Run("同じ車の重なる時間帯に、同じ人が二重にキャンセル待ちを申請することはできない", func(t *testing.T) {
		holder := reservedBy(t, "res-1", "member-2", 2, 4)
		first := waitingBy(t, "wait-1", "member-1", 3, 5)
		err := check(t, availableCar(), "member-1", 2, 4, []entity.Reservation{holder}, []entity.WaitlistEntry{first})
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
		if err := check(t, availableCar(), "member-1", 3, 5, []entity.Reservation{holder}, []entity.WaitlistEntry{first}); err != nil {
			t.Errorf("申請できるはず: %v", err)
		}
	})

	t.Run("別の人が先にキャンセル待ちしていても、申請できる", func(t *testing.T) {
		holder := reservedBy(t, "res-1", "member-2", 2, 4)
		other := waitingBy(t, "wait-1", "member-3", 3, 5)
		if err := check(t, availableCar(), "member-1", 3, 5, []entity.Reservation{holder}, []entity.WaitlistEntry{other}); err != nil {
			t.Errorf("申請できるはず: %v", err)
		}
	})

	t.Run("現在時刻より前から始まる時間帯には、申請できない", func(t *testing.T) {
		holder := reservedBy(t, "res-1", "member-2", 2, 4)
		err := check(t, availableCar(), "member-1", -1, 3, []entity.Reservation{holder}, nil)
		if !errors.Is(err, domain.ErrPastPeriod) {
			t.Errorf("ErrPastPeriod を期待: %v", err)
		}
	})

	t.Run("利用できない車には、申請できない", func(t *testing.T) {
		car := availableCar()
		car.Available = false
		holder := reservedBy(t, "res-1", "member-2", 2, 4)
		err := check(t, car, "member-1", 3, 5, []entity.Reservation{holder}, nil)
		if !errors.Is(err, domain.ErrCarUnavailable) {
			t.Errorf("ErrCarUnavailable を期待: %v", err)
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
	waitIDs := func(ws []entity.WaitlistEntry) []string {
		out := []string{}
		for _, w := range ws {
			out = append(out, w.ID)
		}
		return out
	}

	t.Run("キャンセルで希望の時間帯が空いたキャンセル待ちが、知らせる対象になる", func(t *testing.T) {
		c := cancelled(t)
		w := waitingBy(t, "wait-1", "member-1", 3, 4)
		got := service.WaitersToNotifyOnCancel(c, []entity.WaitlistEntry{w}, []entity.Reservation{c})
		if len(got) != 1 || got[0].ID != "wait-1" {
			t.Errorf("wait-1 が対象のはず: %v", waitIDs(got))
		}
	})

	t.Run("希望の時間帯が、まだ別の予約で一部でも押さえられていれば、対象にしない", func(t *testing.T) {
		c := cancelled(t)
		other := reservedBy(t, "res-2", "member-3", 4, 6)
		w := waitingBy(t, "wait-1", "member-1", 3, 5)
		got := service.WaitersToNotifyOnCancel(c, []entity.WaitlistEntry{w}, []entity.Reservation{c, other})
		if len(got) != 0 {
			t.Errorf("対象はないはず: %v", waitIDs(got))
		}
	})

	t.Run("キャンセルされた予約と時間帯が重ならないキャンセル待ちは、対象にしない", func(t *testing.T) {
		c := cancelled(t)
		w := waitingBy(t, "wait-1", "member-1", 6, 8)
		got := service.WaitersToNotifyOnCancel(c, []entity.WaitlistEntry{w}, []entity.Reservation{c})
		if len(got) != 0 {
			t.Errorf("対象はないはず: %v", waitIDs(got))
		}
	})

	t.Run("取り下げ済みのキャンセル待ちは、対象にしない", func(t *testing.T) {
		c := cancelled(t)
		w := waitingBy(t, "wait-1", "member-1", 3, 4)
		_ = w.Withdraw("member-1")
		got := service.WaitersToNotifyOnCancel(c, []entity.WaitlistEntry{w}, []entity.Reservation{c})
		if len(got) != 0 {
			t.Errorf("対象はないはず: %v", waitIDs(got))
		}
	})

	t.Run("同じ時間帯に複数人がキャンセル待ちしていれば、全員が対象になる", func(t *testing.T) {
		c := cancelled(t)
		a := waitingBy(t, "wait-1", "member-1", 3, 4)
		b := waitingBy(t, "wait-2", "member-3", 2, 3)
		got := service.WaitersToNotifyOnCancel(c, []entity.WaitlistEntry{a, b}, []entity.Reservation{c})
		if len(got) != 2 {
			t.Errorf("2 件が対象のはず: %v", waitIDs(got))
		}
	})
}

func TestWaitersToNotifyOnReschedule(t *testing.T) {
	// rescheduled は、member-2 の予約 res-1(2〜4 時間後)を、startH〜endH 時間後に直した、変更前と変更後を返す。
	rescheduled := func(t *testing.T, startH, endH int) (before, after entity.Reservation) {
		t.Helper()
		before = reservedBy(t, "res-1", "member-2", 2, 4)
		after = before
		if err := after.Reschedule("member-2", period(t, startH, endH), nil, now); err != nil {
			t.Fatal(err)
		}
		return before, after
	}
	waitIDs := func(ws []entity.WaitlistEntry) []string {
		out := []string{}
		for _, w := range ws {
			out = append(out, w.ID)
		}
		return out
	}

	t.Run("日時変更で元の時間帯が空き、希望の時間帯が空いたキャンセル待ちが、知らせる対象になる", func(t *testing.T) {
		before, after := rescheduled(t, 6, 8)
		w := waitingBy(t, "wait-1", "member-1", 3, 4)
		got := service.WaitersToNotifyOnReschedule(before, after, []entity.WaitlistEntry{w}, []entity.Reservation{after})
		if len(got) != 1 || got[0].ID != "wait-1" {
			t.Errorf("wait-1 が対象のはず: %v", waitIDs(got))
		}
	})

	t.Run("変更後の時間帯が、希望の時間帯とまだ重なっていれば、対象にしない", func(t *testing.T) {
		before, after := rescheduled(t, 3, 5)
		w := waitingBy(t, "wait-1", "member-1", 3, 4)
		got := service.WaitersToNotifyOnReschedule(before, after, []entity.WaitlistEntry{w}, []entity.Reservation{after})
		if len(got) != 0 {
			t.Errorf("対象はないはず: %v", waitIDs(got))
		}
	})

	t.Run("変更前の予約が渡されても、変更後の時間帯で判定する", func(t *testing.T) {
		before, after := rescheduled(t, 6, 8)
		w := waitingBy(t, "wait-1", "member-1", 3, 4)
		got := service.WaitersToNotifyOnReschedule(before, after, []entity.WaitlistEntry{w}, []entity.Reservation{before})
		if len(got) != 1 {
			t.Errorf("wait-1 が対象のはず: %v", waitIDs(got))
		}
	})

	t.Run("希望の時間帯が、まだ別の予約で一部でも押さえられていれば、対象にしない", func(t *testing.T) {
		before, after := rescheduled(t, 6, 8)
		other := reservedBy(t, "res-2", "member-3", 4, 5)
		w := waitingBy(t, "wait-1", "member-1", 3, 5)
		got := service.WaitersToNotifyOnReschedule(before, after, []entity.WaitlistEntry{w}, []entity.Reservation{after, other})
		if len(got) != 0 {
			t.Errorf("対象はないはず: %v", waitIDs(got))
		}
	})

	t.Run("変更前の時間帯と重ならないキャンセル待ちは、対象にしない(もともと空いていた)", func(t *testing.T) {
		before, after := rescheduled(t, 10, 12)
		w := waitingBy(t, "wait-1", "member-1", 6, 8)
		got := service.WaitersToNotifyOnReschedule(before, after, []entity.WaitlistEntry{w}, []entity.Reservation{after})
		if len(got) != 0 {
			t.Errorf("対象はないはず: %v", waitIDs(got))
		}
	})

	t.Run("取り下げ済みのキャンセル待ちは、対象にしない", func(t *testing.T) {
		before, after := rescheduled(t, 6, 8)
		w := waitingBy(t, "wait-1", "member-1", 3, 4)
		_ = w.Withdraw("member-1")
		got := service.WaitersToNotifyOnReschedule(before, after, []entity.WaitlistEntry{w}, []entity.Reservation{after})
		if len(got) != 0 {
			t.Errorf("対象はないはず: %v", waitIDs(got))
		}
	})
}
