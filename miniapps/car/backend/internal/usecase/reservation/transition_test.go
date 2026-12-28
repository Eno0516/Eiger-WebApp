package reservation_test

import (
	"context"
	"errors"
	"testing"

	"github.com/enoro/eiger-webapp/miniapps/car/backend/internal/domain"
	"github.com/enoro/eiger-webapp/miniapps/car/backend/internal/domain/entity"
	"github.com/enoro/eiger-webapp/miniapps/car/backend/internal/testutil"
	"github.com/enoro/eiger-webapp/miniapps/car/backend/internal/usecase/reservation"
)

func newCancel(e *testutil.Env) *reservation.CancelUseCase {
	return reservation.NewCancel(e.Cars, e.Reservations, e.Waitlist, e.Members, e.Notifier)
}

func TestCancel(t *testing.T) {
	ctx := context.Background()

	t.Run("本人はキャンセルでき、状態が保存される", func(t *testing.T) {
		e := testutil.NewEnv(t)
		r := e.SeedReservation(t, testutil.Member1, 1, 3)
		uc := newCancel(e)

		if _, err := uc.Execute(ctx, reservation.CancelInput{ReservationID: r.ID, MemberID: testutil.Member1}); err != nil {
			t.Fatalf("キャンセルできるはず: %v", err)
		}
		saved, _ := e.Reservations.FindByID(ctx, r.ID)
		if saved.Status != entity.StatusCancelled {
			t.Errorf("保存された状態は cancelled のはず: %v", saved.Status)
		}
	})

	t.Run("本人以外はキャンセルできず、状態は変わらない", func(t *testing.T) {
		e := testutil.NewEnv(t)
		r := e.SeedReservation(t, testutil.Member1, 1, 3)
		uc := newCancel(e)

		_, err := uc.Execute(ctx, reservation.CancelInput{ReservationID: r.ID, MemberID: testutil.Member2})
		if !errors.Is(err, domain.ErrNotOwner) {
			t.Fatalf("ErrNotOwner を期待: %v", err)
		}
		saved, _ := e.Reservations.FindByID(ctx, r.ID)
		if saved.Status != entity.StatusReserved {
			t.Errorf("状態は変わらないはず: %v", saved.Status)
		}
	})

	t.Run("サークルのメンバーでなくなった人はキャンセルできない", func(t *testing.T) {
		e := testutil.NewEnv(t)
		r := e.SeedReservation(t, testutil.Outsider, 1, 3) // 予約後に脱退した想定
		uc := newCancel(e)

		_, err := uc.Execute(ctx, reservation.CancelInput{ReservationID: r.ID, MemberID: testutil.Outsider})
		if !errors.Is(err, domain.ErrNotMember) {
			t.Errorf("ErrNotMember を期待: %v", err)
		}
	})

	t.Run("存在しない予約はキャンセルできない", func(t *testing.T) {
		e := testutil.NewEnv(t)
		uc := newCancel(e)
		_, err := uc.Execute(ctx, reservation.CancelInput{ReservationID: "none", MemberID: testutil.Member1})
		if !errors.Is(err, domain.ErrNotFound) {
			t.Errorf("ErrNotFound を期待: %v", err)
		}
	})

	t.Run("キャンセルで希望の時間帯が空いたキャンセル待ちの人に、空きが出たことが通知される", func(t *testing.T) {
		e := testutil.NewEnv(t)
		r := e.SeedReservation(t, testutil.Member1, 2, 4)
		e.SeedWaitlist(t, testutil.Member2, 3, 4)

		if _, err := newCancel(e).Execute(ctx, reservation.CancelInput{ReservationID: r.ID, MemberID: testutil.Member1}); err != nil {
			t.Fatal(err)
		}

		if len(e.Notifier.Freed) != 1 {
			t.Fatalf("通知は 1 件のはず: %+v", e.Notifier.Freed)
		}
		got := e.Notifier.Freed[0]
		if got.WaiterMemberID != testutil.Member2 || got.CarName != e.Car.Name || !got.Start.Equal(e.After(3)) || !got.End.Equal(e.After(4)) {
			t.Errorf("通知の内容が想定と違う(宛先・車名・希望の時間帯): %+v", got)
		}
	})

	t.Run("希望の時間帯がまだ別の予約で押さえられているキャンセル待ちには、通知しない", func(t *testing.T) {
		e := testutil.NewEnv(t)
		e.Members.Add(testutil.CircleID, "member-3")
		r := e.SeedReservation(t, testutil.Member1, 2, 4)
		e.SeedReservation(t, "member-3", 4, 6)
		e.SeedWaitlist(t, testutil.Member2, 3, 5)

		if _, err := newCancel(e).Execute(ctx, reservation.CancelInput{ReservationID: r.ID, MemberID: testutil.Member1}); err != nil {
			t.Fatal(err)
		}

		if len(e.Notifier.Freed) != 0 {
			t.Errorf("通知しないはず: %+v", e.Notifier.Freed)
		}
	})

	t.Run("取り下げ済みのキャンセル待ちには、通知しない", func(t *testing.T) {
		e := testutil.NewEnv(t)
		r := e.SeedReservation(t, testutil.Member1, 2, 4)
		w := e.SeedWaitlist(t, testutil.Member2, 3, 4)
		_ = w.Withdraw(testutil.Member2)
		_ = e.Waitlist.Save(ctx, w)

		if _, err := newCancel(e).Execute(ctx, reservation.CancelInput{ReservationID: r.ID, MemberID: testutil.Member1}); err != nil {
			t.Fatal(err)
		}

		if len(e.Notifier.Freed) != 0 {
			t.Errorf("通知しないはず: %+v", e.Notifier.Freed)
		}
	})

	t.Run("キャンセルできなかったときは、通知しない", func(t *testing.T) {
		e := testutil.NewEnv(t)
		r := e.SeedReservation(t, testutil.Member1, 2, 4)
		e.SeedWaitlist(t, testutil.Member2, 3, 4)

		_, _ = newCancel(e).Execute(ctx, reservation.CancelInput{ReservationID: r.ID, MemberID: testutil.Member2}) // 本人以外

		if len(e.Notifier.Freed) != 0 {
			t.Errorf("通知しないはず: %+v", e.Notifier.Freed)
		}
	})
}

func TestStart(t *testing.T) {
	ctx := context.Background()

	t.Run("本人は利用を開始でき、状態が保存される", func(t *testing.T) {
		e := testutil.NewEnv(t)
		r := e.SeedReservation(t, testutil.Member1, 1, 3)
		uc := reservation.NewStart(e.Reservations, e.Members)

		if _, err := uc.Execute(ctx, reservation.StartInput{ReservationID: r.ID, MemberID: testutil.Member1}); err != nil {
			t.Fatalf("開始できるはず: %v", err)
		}
		saved, _ := e.Reservations.FindByID(ctx, r.ID)
		if saved.Status != entity.StatusInUse {
			t.Errorf("保存された状態は in_use のはず: %v", saved.Status)
		}
	})

	t.Run("本人以外は利用を開始できない", func(t *testing.T) {
		e := testutil.NewEnv(t)
		r := e.SeedReservation(t, testutil.Member1, 1, 3)
		uc := reservation.NewStart(e.Reservations, e.Members)

		_, err := uc.Execute(ctx, reservation.StartInput{ReservationID: r.ID, MemberID: testutil.Member2})
		if !errors.Is(err, domain.ErrNotOwner) {
			t.Errorf("ErrNotOwner を期待: %v", err)
		}
	})
}
