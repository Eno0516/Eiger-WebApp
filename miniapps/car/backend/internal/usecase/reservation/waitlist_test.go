package reservation_test

import (
	"context"
	"errors"
	"testing"

	"github.com/enoro/eiger-webapp/miniapps/car/backend/internal/domain"
	"github.com/enoro/eiger-webapp/miniapps/car/backend/internal/domain/entity"
	"github.com/enoro/eiger-webapp/miniapps/car/backend/internal/testutil"
	"github.com/enoro/eiger-webapp/miniapps/car/backend/internal/usecase/port"
	"github.com/enoro/eiger-webapp/miniapps/car/backend/internal/usecase/reservation"
)

func newWaitlist(e *testutil.Env) *reservation.WaitlistUseCase {
	return reservation.NewWaitlist(e.Cars, e.Reservations, e.Waitlist, e.Members, e.Notifier, e.Clock, e.IDs)
}

func TestWaitlist(t *testing.T) {
	ctx := context.Background()

	t.Run("先に予約が入っている時間帯に、キャンセル待ちを申請でき、申請が保存される", func(t *testing.T) {
		e := testutil.NewEnv(t)
		e.SeedReservation(t, testutil.Member2, 2, 4)
		got, err := newWaitlist(e).Execute(ctx, reservation.WaitlistInput{
			CarID: testutil.CarID, MemberID: testutil.Member1, Start: e.After(3), End: e.After(5),
		})
		if err != nil {
			t.Fatalf("申請できるはず: %v", err)
		}
		if got.ID == "" || got.MemberID != testutil.Member1 || got.CarID != testutil.CarID {
			t.Errorf("キャンセル待ちの内容が想定と違う: %+v", got)
		}
		saved, _ := e.Waitlist.ListByCarInRange(ctx, testutil.CarID, e.Period(t, 0, 10))
		if len(saved) != 1 || saved[0].ID != got.ID {
			t.Errorf("キャンセル待ちが保存されていない: %+v", saved)
		}
	})

	t.Run("申請すると、先に予約している人に、その予約にキャンセル待ちがいることが通知される", func(t *testing.T) {
		e := testutil.NewEnv(t)
		e.SeedReservation(t, testutil.Member2, 2, 4)
		if _, err := newWaitlist(e).Execute(ctx, reservation.WaitlistInput{
			CarID: testutil.CarID, MemberID: testutil.Member1, Start: e.After(3), End: e.After(5),
		}); err != nil {
			t.Fatal(err)
		}
		want := port.WaitlistNotice{HolderMemberID: testutil.Member2, CarName: e.Car.Name, Start: e.After(2), End: e.After(4)}
		if len(e.Notifier.Sent) != 1 {
			t.Fatalf("通知は 1 件のはず: %+v", e.Notifier.Sent)
		}
		got := e.Notifier.Sent[0]
		if got.HolderMemberID != want.HolderMemberID || got.CarName != want.CarName || !got.Start.Equal(want.Start) || !got.End.Equal(want.End) {
			t.Errorf("予約者への通知が想定と違う: got %+v, want %+v", got, want)
		}
	})

	t.Run("申請した時間帯に複数の予約が重なっていれば、それぞれの予約者に通知される", func(t *testing.T) {
		e := testutil.NewEnv(t)
		e.Members.Add(testutil.CircleID, "member-3")
		e.SeedReservation(t, testutil.Member2, 2, 4)
		e.SeedReservation(t, "member-3", 4, 6)
		if _, err := newWaitlist(e).Execute(ctx, reservation.WaitlistInput{
			CarID: testutil.CarID, MemberID: testutil.Member1, Start: e.After(3), End: e.After(5),
		}); err != nil {
			t.Fatal(err)
		}
		if len(e.Notifier.Sent) != 2 || e.Notifier.Sent[0].HolderMemberID != testutil.Member2 || e.Notifier.Sent[1].HolderMemberID != "member-3" {
			t.Errorf("2 人の予約者に通知されるはず: %+v", e.Notifier.Sent)
		}
	})

	t.Run("空いている時間帯には申請できず、保存も通知もされない", func(t *testing.T) {
		e := testutil.NewEnv(t)
		_, err := newWaitlist(e).Execute(ctx, reservation.WaitlistInput{
			CarID: testutil.CarID, MemberID: testutil.Member1, Start: e.After(3), End: e.After(5),
		})
		if !errors.Is(err, domain.ErrNoConflict) {
			t.Fatalf("ErrNoConflict を期待: %v", err)
		}
		saved, _ := e.Waitlist.ListByCarInRange(ctx, testutil.CarID, e.Period(t, 0, 10))
		if len(saved) != 0 || len(e.Notifier.Sent) != 0 {
			t.Errorf("保存も通知もされないはず: %+v %+v", saved, e.Notifier.Sent)
		}
	})

	t.Run("同じ時間帯に二重に申請すると拒否され、予約者に重ねて通知されない", func(t *testing.T) {
		e := testutil.NewEnv(t)
		e.SeedReservation(t, testutil.Member2, 2, 4)
		in := reservation.WaitlistInput{CarID: testutil.CarID, MemberID: testutil.Member1, Start: e.After(3), End: e.After(5)}
		if _, err := newWaitlist(e).Execute(ctx, in); err != nil {
			t.Fatal(err)
		}
		_, err := newWaitlist(e).Execute(ctx, in)
		if !errors.Is(err, domain.ErrAlreadyWaitlisted) {
			t.Fatalf("ErrAlreadyWaitlisted を期待: %v", err)
		}
		if len(e.Notifier.Sent) != 1 {
			t.Errorf("通知は最初の 1 回だけのはず: %d 回", len(e.Notifier.Sent))
		}
	})

	t.Run("サークルのメンバーでない人は申請できない", func(t *testing.T) {
		e := testutil.NewEnv(t)
		e.SeedReservation(t, testutil.Member2, 2, 4)
		_, err := newWaitlist(e).Execute(ctx, reservation.WaitlistInput{
			CarID: testutil.CarID, MemberID: testutil.Outsider, Start: e.After(3), End: e.After(5),
		})
		if !errors.Is(err, domain.ErrNotMember) {
			t.Errorf("ErrNotMember を期待: %v", err)
		}
	})

	t.Run("存在しない車には申請できない", func(t *testing.T) {
		e := testutil.NewEnv(t)
		_, err := newWaitlist(e).Execute(ctx, reservation.WaitlistInput{
			CarID: "none", MemberID: testutil.Member1, Start: e.After(3), End: e.After(5),
		})
		if !errors.Is(err, domain.ErrNotFound) {
			t.Errorf("ErrNotFound を期待: %v", err)
		}
	})

	t.Run("期間が不正だと申請できない", func(t *testing.T) {
		e := testutil.NewEnv(t)
		_, err := newWaitlist(e).Execute(ctx, reservation.WaitlistInput{
			CarID: testutil.CarID, MemberID: testutil.Member1, Start: e.After(5), End: e.After(3),
		})
		if !errors.Is(err, domain.ErrInvalidPeriod) {
			t.Errorf("ErrInvalidPeriod を期待: %v", err)
		}
	})
}

func TestWithdrawWaitlist(t *testing.T) {
	ctx := context.Background()
	newWithdraw := func(e *testutil.Env) *reservation.WithdrawWaitlistUseCase {
		return reservation.NewWithdrawWaitlist(e.Waitlist, e.Members)
	}

	t.Run("申請した本人は取り下げられ、状態が保存される", func(t *testing.T) {
		e := testutil.NewEnv(t)
		w := e.SeedWaitlist(t, testutil.Member1, 3, 5)

		got, err := newWithdraw(e).Execute(ctx, reservation.WithdrawWaitlistInput{WaitlistID: w.ID, MemberID: testutil.Member1})
		if err != nil {
			t.Fatalf("取り下げられるはず: %v", err)
		}
		saved, _ := e.Waitlist.FindByID(ctx, w.ID)
		if got.Status != entity.WaitlistWithdrawn || saved.Status != entity.WaitlistWithdrawn {
			t.Errorf("保存された状態は withdrawn のはず: %v / %v", got.Status, saved.Status)
		}
	})

	t.Run("本人以外は取り下げられず、状態は変わらない", func(t *testing.T) {
		e := testutil.NewEnv(t)
		w := e.SeedWaitlist(t, testutil.Member1, 3, 5)

		_, err := newWithdraw(e).Execute(ctx, reservation.WithdrawWaitlistInput{WaitlistID: w.ID, MemberID: testutil.Member2})
		if !errors.Is(err, domain.ErrNotOwner) {
			t.Fatalf("ErrNotOwner を期待: %v", err)
		}
		saved, _ := e.Waitlist.FindByID(ctx, w.ID)
		if saved.Status != entity.WaitlistWaiting {
			t.Errorf("状態は変わらないはず: %v", saved.Status)
		}
	})

	t.Run("サークルのメンバーでなくなった人は取り下げられない", func(t *testing.T) {
		e := testutil.NewEnv(t)
		w := e.SeedWaitlist(t, testutil.Outsider, 3, 5) // 申請後に脱退した想定

		_, err := newWithdraw(e).Execute(ctx, reservation.WithdrawWaitlistInput{WaitlistID: w.ID, MemberID: testutil.Outsider})
		if !errors.Is(err, domain.ErrNotMember) {
			t.Errorf("ErrNotMember を期待: %v", err)
		}
	})

	t.Run("存在しないキャンセル待ちは取り下げられない", func(t *testing.T) {
		e := testutil.NewEnv(t)
		_, err := newWithdraw(e).Execute(ctx, reservation.WithdrawWaitlistInput{WaitlistID: "none", MemberID: testutil.Member1})
		if !errors.Is(err, domain.ErrNotFound) {
			t.Errorf("ErrNotFound を期待: %v", err)
		}
	})
}

func TestListMyWaitlist(t *testing.T) {
	ctx := context.Background()
	newList := func(e *testutil.Env) *reservation.ListMyWaitlistUseCase {
		return reservation.NewListMyWaitlist(e.Waitlist, e.Members, e.Clock)
	}

	t.Run("自分のキャンセル待ちのうち、キャンセル待ち中で、まだ終わっていないものだけを返す", func(t *testing.T) {
		e := testutil.NewEnv(t)
		mine := e.SeedWaitlist(t, testutil.Member1, 3, 5)
		e.SeedWaitlist(t, testutil.Member1, -5, -3) // 終わったもの
		withdrawn := e.SeedWaitlist(t, testutil.Member1, 6, 8)
		_ = withdrawn.Withdraw(testutil.Member1)
		_ = e.Waitlist.Save(ctx, withdrawn)
		e.SeedWaitlist(t, testutil.Member2, 3, 5) // 他人のもの

		got, err := newList(e).Execute(ctx, reservation.ListMyWaitlistInput{CircleID: testutil.CircleID, MemberID: testutil.Member1})
		if err != nil {
			t.Fatal(err)
		}
		if len(got) != 1 || got[0].ID != mine.ID {
			t.Errorf("%s の 1 件だけのはず: %+v", mine.ID, got)
		}
	})

	t.Run("サークルのメンバーでない人は見られない", func(t *testing.T) {
		e := testutil.NewEnv(t)
		_, err := newList(e).Execute(ctx, reservation.ListMyWaitlistInput{CircleID: testutil.CircleID, MemberID: testutil.Outsider})
		if !errors.Is(err, domain.ErrNotMember) {
			t.Errorf("ErrNotMember を期待: %v", err)
		}
	})
}
