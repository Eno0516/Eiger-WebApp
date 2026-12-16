package entity_test

import (
	"errors"
	"testing"
	"time"

	"github.com/enoro/eiger-webapp/miniapps/car/backend/internal/domain"
	"github.com/enoro/eiger-webapp/miniapps/car/backend/internal/domain/entity"
	"github.com/enoro/eiger-webapp/miniapps/car/backend/internal/domain/valueobject"
)

// テスト全体で使う「現在時刻」と、そこからの時刻ヘルパー。
// 現在時刻はドメインが時計を持たず、引数で受け取る設計にしている。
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
	return entity.Car{ID: "car-1", CircleID: "circle-1", Name: "サークルカー", PlateNumber: "品川 300 あ 12-34", Available: true}
}

// newReserved は、car-1 を member-1 が 1〜3 時間後に予約した状態を作る。
func newReserved(t *testing.T) entity.Reservation {
	t.Helper()
	r, err := entity.NewReservation("res-1", availableCar(), "member-1", period(t, 1, 3), nil, now)
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func TestNewReservation(t *testing.T) {
	t.Run("条件を満たせば予約でき、状態は reserved になる", func(t *testing.T) {
		r, err := entity.NewReservation("res-1", availableCar(), "member-1", period(t, 1, 3), nil, now)
		if err != nil {
			t.Fatalf("予約できるはず: %v", err)
		}
		if r.Status != entity.StatusReserved {
			t.Errorf("状態は reserved のはず: %v", r.Status)
		}
		if r.CarID != "car-1" || r.CircleID != "circle-1" || r.MemberID != "member-1" {
			t.Errorf("車・サークル・借りる人が保持されていない: %+v", r)
		}
	})

	t.Run("過去から始まる予約は作れない", func(t *testing.T) {
		_, err := entity.NewReservation("res-1", availableCar(), "member-1", period(t, -1, 2), nil, now)
		if !errors.Is(err, domain.ErrPastPeriod) {
			t.Errorf("ErrPastPeriod を期待: %v", err)
		}
	})

	t.Run("ちょうど今から始まる予約は作れる", func(t *testing.T) {
		if _, err := entity.NewReservation("res-1", availableCar(), "member-1", period(t, 0, 2), nil, now); err != nil {
			t.Errorf("作れるはず: %v", err)
		}
	})

	t.Run("利用不可の車は予約できない", func(t *testing.T) {
		car := availableCar()
		car.Available = false
		_, err := entity.NewReservation("res-1", car, "member-1", period(t, 1, 3), nil, now)
		if !errors.Is(err, domain.ErrCarUnavailable) {
			t.Errorf("ErrCarUnavailable を期待: %v", err)
		}
	})
}

func TestNewReservation_時間帯の重複(t *testing.T) {
	existing := func(status entity.ReservationStatus, carID string) []entity.Reservation {
		return []entity.Reservation{{ID: "res-0", CarID: carID, Period: period(t, 2, 4), Status: status}}
	}
	reserve := func(others []entity.Reservation) error {
		_, err := entity.NewReservation("res-1", availableCar(), "member-1", period(t, 3, 5), others, now)
		return err
	}

	t.Run("同じ車の予約済みの時間帯と重なると予約できない", func(t *testing.T) {
		if err := reserve(existing(entity.StatusReserved, "car-1")); !errors.Is(err, domain.ErrReservationConflict) {
			t.Errorf("ErrReservationConflict を期待: %v", err)
		}
	})

	t.Run("同じ車の利用中の時間帯と重なると予約できない", func(t *testing.T) {
		if err := reserve(existing(entity.StatusInUse, "car-1")); !errors.Is(err, domain.ErrReservationConflict) {
			t.Errorf("ErrReservationConflict を期待: %v", err)
		}
	})

	t.Run("キャンセル済みの予約とは重なっても予約できる", func(t *testing.T) {
		if err := reserve(existing(entity.StatusCancelled, "car-1")); err != nil {
			t.Errorf("予約できるはず: %v", err)
		}
	})

	t.Run("返却済みの予約とは重なっても予約できる", func(t *testing.T) {
		if err := reserve(existing(entity.StatusReturned, "car-1")); err != nil {
			t.Errorf("予約できるはず: %v", err)
		}
	})

	t.Run("別の車の予約とは重なっても予約できる", func(t *testing.T) {
		if err := reserve(existing(entity.StatusReserved, "car-2")); err != nil {
			t.Errorf("予約できるはず: %v", err)
		}
	})

	t.Run("時間帯が接しているだけなら予約できる", func(t *testing.T) {
		others := []entity.Reservation{{ID: "res-0", CarID: "car-1", Period: period(t, 1, 3), Status: entity.StatusReserved}}
		if err := reserve(others); err != nil {
			t.Errorf("予約できるはず: %v", err)
		}
	})
}

func TestReservation_Cancel(t *testing.T) {
	t.Run("予約した本人は、予約済みの予約をキャンセルできる", func(t *testing.T) {
		r := newReserved(t)
		if err := r.Cancel("member-1"); err != nil {
			t.Fatalf("キャンセルできるはず: %v", err)
		}
		if r.Status != entity.StatusCancelled {
			t.Errorf("状態は cancelled のはず: %v", r.Status)
		}
	})

	t.Run("本人以外はキャンセルできない", func(t *testing.T) {
		r := newReserved(t)
		if err := r.Cancel("member-2"); !errors.Is(err, domain.ErrNotOwner) {
			t.Errorf("ErrNotOwner を期待: %v", err)
		}
		if r.Status != entity.StatusReserved {
			t.Errorf("状態は変わらないはず: %v", r.Status)
		}
	})

	t.Run("利用中の予約はキャンセルできない", func(t *testing.T) {
		r := newReserved(t)
		_ = r.Start("member-1")
		if err := r.Cancel("member-1"); !errors.Is(err, domain.ErrInvalidStatus) {
			t.Errorf("ErrInvalidStatus を期待: %v", err)
		}
	})
}

func TestReservation_Start(t *testing.T) {
	t.Run("予約した本人は利用を開始でき、状態は in_use になる", func(t *testing.T) {
		r := newReserved(t)
		if err := r.Start("member-1"); err != nil {
			t.Fatalf("開始できるはず: %v", err)
		}
		if r.Status != entity.StatusInUse {
			t.Errorf("状態は in_use のはず: %v", r.Status)
		}
	})

	t.Run("本人以外は利用を開始できない", func(t *testing.T) {
		r := newReserved(t)
		if err := r.Start("member-2"); !errors.Is(err, domain.ErrNotOwner) {
			t.Errorf("ErrNotOwner を期待: %v", err)
		}
	})

	t.Run("キャンセル済みの予約は利用を開始できない", func(t *testing.T) {
		r := newReserved(t)
		_ = r.Cancel("member-1")
		if err := r.Start("member-1"); !errors.Is(err, domain.ErrInvalidStatus) {
			t.Errorf("ErrInvalidStatus を期待: %v", err)
		}
	})
}

func TestReservation_Return(t *testing.T) {
	inUse := func(t *testing.T) entity.Reservation {
		r := newReserved(t)
		if err := r.Start("member-1"); err != nil {
			t.Fatal(err)
		}
		return r
	}

	t.Run("返却すると走行距離とメモが記録され、状態は returned になる", func(t *testing.T) {
		r := inUse(t)
		if err := r.Return("member-1", 42, "給油済み", after(3)); err != nil {
			t.Fatalf("返却できるはず: %v", err)
		}
		if r.Status != entity.StatusReturned {
			t.Errorf("状態は returned のはず: %v", r.Status)
		}
		if r.DistanceKm != 42 || r.ReturnNote != "給油済み" || !r.ReturnedAt.Equal(after(3)) {
			t.Errorf("返却内容が記録されていない: %+v", r)
		}
	})

	t.Run("走行距離が 0 でも返却できる", func(t *testing.T) {
		r := inUse(t)
		if err := r.Return("member-1", 0, "", after(3)); err != nil {
			t.Errorf("返却できるはず: %v", err)
		}
	})

	t.Run("走行距離が負だと返却できない", func(t *testing.T) {
		r := inUse(t)
		if err := r.Return("member-1", -1, "", after(3)); !errors.Is(err, domain.ErrInvalidDistance) {
			t.Errorf("ErrInvalidDistance を期待: %v", err)
		}
		if r.Status != entity.StatusInUse {
			t.Errorf("状態は変わらないはず: %v", r.Status)
		}
	})

	t.Run("本人以外は返却できない", func(t *testing.T) {
		r := inUse(t)
		if err := r.Return("member-2", 10, "", after(3)); !errors.Is(err, domain.ErrNotOwner) {
			t.Errorf("ErrNotOwner を期待: %v", err)
		}
	})

	t.Run("利用を開始していない予約は返却できない", func(t *testing.T) {
		r := newReserved(t)
		if err := r.Return("member-1", 10, "", after(3)); !errors.Is(err, domain.ErrInvalidStatus) {
			t.Errorf("ErrInvalidStatus を期待: %v", err)
		}
	})
}

func TestAdjacentReservations(t *testing.T) {
	const window = 3 * time.Hour
	// target は 10〜12 時間後。他の予約を hours 指定で作る。
	target, err := entity.NewReservation("target", availableCar(), "member-1", period(t, 10, 12), nil, now)
	if err != nil {
		t.Fatal(err)
	}
	other := func(id string, startH, endH int, status entity.ReservationStatus) entity.Reservation {
		r, err := entity.NewReservation(id, availableCar(), "member-2", period(t, startH, endH), nil, now)
		if err != nil {
			t.Fatal(err)
		}
		r.Status = status
		return r
	}

	t.Run("直前の予約の終了から開始まで 3 時間以内なら、直前として見つかる", func(t *testing.T) {
		prev, next := entity.AdjacentReservations(target, []entity.Reservation{other("p", 5, 7, entity.StatusReserved)}, window)
		if prev == nil || prev.ID != "p" || next != nil {
			t.Errorf("直前だけ見つかるはず: prev=%v next=%v", prev, next)
		}
	})

	t.Run("直後の予約の開始が終了から 3 時間以内なら、直後として見つかる", func(t *testing.T) {
		prev, next := entity.AdjacentReservations(target, []entity.Reservation{other("n", 15, 17, entity.StatusReserved)}, window)
		if next == nil || next.ID != "n" || prev != nil {
			t.Errorf("直後だけ見つかるはず: prev=%v next=%v", prev, next)
		}
	})

	t.Run("ちょうど 3 時間なら含み、3 時間を超えると含まない", func(t *testing.T) {
		prev, next := entity.AdjacentReservations(target, []entity.Reservation{
			other("p", 4, 7, entity.StatusReserved),   // 終了 7 → 開始 10 まで 3 時間
			other("n", 15, 17, entity.StatusReserved), // 終了 12 → 開始 15 まで 3 時間
		}, window)
		if prev == nil || next == nil {
			t.Errorf("ちょうど 3 時間は含むはず: prev=%v next=%v", prev, next)
		}
		prev, next = entity.AdjacentReservations(target, []entity.Reservation{
			other("p", 4, 6, entity.StatusReserved),   // 4 時間空く
			other("n", 16, 18, entity.StatusReserved), // 4 時間空く
		}, window)
		if prev != nil || next != nil {
			t.Errorf("3 時間を超えたら見つからないはず: prev=%v next=%v", prev, next)
		}
	})

	t.Run("隣り合う予約が複数あれば、いちばん近いものを選ぶ", func(t *testing.T) {
		prev, next := entity.AdjacentReservations(target, []entity.Reservation{
			other("p-far", 5, 6, entity.StatusReserved), other("p-near", 7, 9, entity.StatusReserved),
			other("n-far", 16, 17, entity.StatusReserved), other("n-near", 13, 14, entity.StatusReserved),
		}, window)
		if prev == nil || prev.ID != "p-near" || next == nil || next.ID != "n-near" {
			t.Errorf("近い方を選ぶはず: prev=%v next=%v", prev, next)
		}
	})

	t.Run("キャンセル済み・返却済みの予約は対象にしない", func(t *testing.T) {
		prev, next := entity.AdjacentReservations(target, []entity.Reservation{
			other("p", 5, 7, entity.StatusCancelled), other("n", 13, 14, entity.StatusReturned),
		}, window)
		if prev != nil || next != nil {
			t.Errorf("見つからないはず: prev=%v next=%v", prev, next)
		}
	})

	t.Run("別の車の予約は対象にしない", func(t *testing.T) {
		o := other("p", 5, 7, entity.StatusReserved)
		o.CarID = "car-2"
		prev, _ := entity.AdjacentReservations(target, []entity.Reservation{o}, window)
		if prev != nil {
			t.Errorf("見つからないはず: %v", prev)
		}
	})
}

func TestReschedule(t *testing.T) {
	t.Run("本人は、予約済みの予約の日時を直せる", func(t *testing.T) {
		r := newReserved(t)
		if err := r.Reschedule("member-1", period(t, 5, 7), nil, now); err != nil {
			t.Fatalf("直せるはず: %v", err)
		}
		if !r.Period.Start().Equal(after(5)) || !r.Period.End().Equal(after(7)) || r.Status != entity.StatusReserved {
			t.Errorf("日時だけが変わるはず: %+v", r)
		}
	})

	t.Run("自分の元の時間帯と重なる日時には直せる", func(t *testing.T) {
		r := newReserved(t) // 1〜3 時間後
		if err := r.Reschedule("member-1", period(t, 2, 5), []entity.Reservation{r}, now); err != nil {
			t.Errorf("自分自身とは重複しないはず: %v", err)
		}
	})

	t.Run("別の予約と重なる日時には直せず、元の日時のまま", func(t *testing.T) {
		r := newReserved(t)
		other, err := entity.NewReservation("res-2", availableCar(), "member-2", period(t, 5, 8), nil, now)
		if err != nil {
			t.Fatal(err)
		}
		err = r.Reschedule("member-1", period(t, 6, 9), []entity.Reservation{other}, now)
		if !errors.Is(err, domain.ErrReservationConflict) {
			t.Fatalf("ErrReservationConflict を期待: %v", err)
		}
		if !r.Period.Start().Equal(after(1)) {
			t.Errorf("元の日時のままのはず: %+v", r.Period)
		}
	})

	t.Run("本人以外は直せない", func(t *testing.T) {
		r := newReserved(t)
		if err := r.Reschedule("member-2", period(t, 5, 7), nil, now); !errors.Is(err, domain.ErrNotOwner) {
			t.Errorf("ErrNotOwner を期待: %v", err)
		}
	})

	t.Run("利用中・返却済み・キャンセル済みの予約は直せない", func(t *testing.T) {
		for _, st := range []entity.ReservationStatus{entity.StatusInUse, entity.StatusReturned, entity.StatusCancelled} {
			r := newReserved(t)
			r.Status = st
			if err := r.Reschedule("member-1", period(t, 5, 7), nil, now); !errors.Is(err, domain.ErrInvalidStatus) {
				t.Errorf("%s は ErrInvalidStatus を期待: %v", st, err)
			}
		}
	})

	t.Run("過去から始まる日時には直せない", func(t *testing.T) {
		r := newReserved(t)
		if err := r.Reschedule("member-1", period(t, -1, 2), nil, now); !errors.Is(err, domain.ErrPastPeriod) {
			t.Errorf("ErrPastPeriod を期待: %v", err)
		}
	})
}
