package reservation_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/enoro/eiger-webapp/miniapps/car/backend/internal/domain"
	"github.com/enoro/eiger-webapp/miniapps/car/backend/internal/testutil"
	"github.com/enoro/eiger-webapp/miniapps/car/backend/internal/usecase/reservation"
)

func newReschedule(e *testutil.Env) *reservation.RescheduleUseCase {
	adjacent := reservation.NewAdjacentNotifier(e.Reservations, e.Names, e.Grades, e.Messenger)
	return reservation.NewReschedule(e.Cars, e.Reservations, e.Waitlist, e.Members, e.Clock, adjacent, e.Notifier)
}

func TestReschedule(t *testing.T) {
	ctx := context.Background()

	t.Run("本人は日時を直せ、直した日時が保存される", func(t *testing.T) {
		e := testutil.NewEnv(t)
		r := e.SeedReservation(t, testutil.Member1, 1, 3)
		got, err := newReschedule(e).Execute(ctx, reservation.RescheduleInput{
			ReservationID: r.ID, MemberID: testutil.Member1, Start: e.After(5), End: e.After(8),
		})
		if err != nil {
			t.Fatalf("直せるはず: %v", err)
		}
		saved, _ := e.Reservations.FindByID(ctx, r.ID)
		if !saved.Period.Start().Equal(e.After(5)) || !saved.Period.End().Equal(e.After(8)) || got.ID != r.ID {
			t.Errorf("保存された日時が想定と違う: %+v", saved.Period)
		}
	})

	t.Run("本人以外は直せず、日時は変わらない", func(t *testing.T) {
		e := testutil.NewEnv(t)
		r := e.SeedReservation(t, testutil.Member1, 1, 3)
		_, err := newReschedule(e).Execute(ctx, reservation.RescheduleInput{
			ReservationID: r.ID, MemberID: testutil.Member2, Start: e.After(5), End: e.After(8),
		})
		if !errors.Is(err, domain.ErrNotOwner) {
			t.Fatalf("ErrNotOwner を期待: %v", err)
		}
		saved, _ := e.Reservations.FindByID(ctx, r.ID)
		if !saved.Period.Start().Equal(e.After(1)) {
			t.Errorf("日時は変わらないはず: %+v", saved.Period)
		}
	})

	t.Run("サークルのメンバーでなくなった人は直せない", func(t *testing.T) {
		e := testutil.NewEnv(t)
		r := e.SeedReservation(t, testutil.Outsider, 1, 3)
		_, err := newReschedule(e).Execute(ctx, reservation.RescheduleInput{
			ReservationID: r.ID, MemberID: testutil.Outsider, Start: e.After(5), End: e.After(8),
		})
		if !errors.Is(err, domain.ErrNotMember) {
			t.Errorf("ErrNotMember を期待: %v", err)
		}
	})

	t.Run("存在しない予約は直せない", func(t *testing.T) {
		e := testutil.NewEnv(t)
		_, err := newReschedule(e).Execute(ctx, reservation.RescheduleInput{
			ReservationID: "none", MemberID: testutil.Member1, Start: e.After(5), End: e.After(8),
		})
		if !errors.Is(err, domain.ErrNotFound) {
			t.Errorf("ErrNotFound を期待: %v", err)
		}
	})

	t.Run("期間が不正だと直せない", func(t *testing.T) {
		e := testutil.NewEnv(t)
		r := e.SeedReservation(t, testutil.Member1, 1, 3)
		_, err := newReschedule(e).Execute(ctx, reservation.RescheduleInput{
			ReservationID: r.ID, MemberID: testutil.Member1, Start: e.After(8), End: e.After(5),
		})
		if !errors.Is(err, domain.ErrInvalidPeriod) {
			t.Errorf("ErrInvalidPeriod を期待: %v", err)
		}
	})

	t.Run("別の予約と重なる日時には直せず、元の日時のまま", func(t *testing.T) {
		e := testutil.NewEnv(t)
		r := e.SeedReservation(t, testutil.Member1, 1, 3)
		e.SeedReservation(t, testutil.Member2, 6, 9)
		_, err := newReschedule(e).Execute(ctx, reservation.RescheduleInput{
			ReservationID: r.ID, MemberID: testutil.Member1, Start: e.After(8), End: e.After(10),
		})
		if !errors.Is(err, domain.ErrReservationConflict) {
			t.Fatalf("ErrReservationConflict を期待: %v", err)
		}
		saved, _ := e.Reservations.FindByID(ctx, r.ID)
		if !saved.Period.Start().Equal(e.After(1)) {
			t.Errorf("元の日時のままのはず: %+v", saved.Period)
		}
	})

	t.Run("直した日時の前後 3 時間以内に別の人の予約があると、双方に通知される", func(t *testing.T) {
		e := testutil.NewEnv(t)
		r := e.SeedReservation(t, testutil.Member1, 1, 3)
		e.SeedReservation(t, testutil.Member2, 14, 16)
		if _, err := newReschedule(e).Execute(ctx, reservation.RescheduleInput{
			ReservationID: r.ID, MemberID: testutil.Member1, Start: e.After(10), End: e.After(12),
		}); err != nil {
			t.Fatal(err)
		}
		if got := e.Messenger.To(testutil.Member1); len(got) != 1 || !strings.Contains(got[0].Text, "次に借りる人") {
			t.Errorf("先の人に、次の人が通知されるはず: %+v", got)
		}
		if got := e.Messenger.To(testutil.Member2); len(got) != 1 || !strings.Contains(got[0].Text, "直前に借りる人") {
			t.Errorf("後の人に、直前の人が通知されるはず: %+v", got)
		}
	})

	t.Run("直した日時の直前 3 時間以内に別の人の予約があると、直した人が「後の人」として双方に通知される", func(t *testing.T) {
		e := testutil.NewEnv(t)
		r := e.SeedReservation(t, testutil.Member1, 1, 3)
		e.SeedReservation(t, testutil.Member2, 4, 7)
		if _, err := newReschedule(e).Execute(ctx, reservation.RescheduleInput{
			ReservationID: r.ID, MemberID: testutil.Member1, Start: e.After(10), End: e.After(12),
		}); err != nil {
			t.Fatal(err)
		}
		if got := e.Messenger.To(testutil.Member2); len(got) != 1 || !strings.Contains(got[0].Text, "次に借りる人") {
			t.Errorf("先の人(member-2)に、次の人が通知されるはず: %+v", got)
		}
		if got := e.Messenger.To(testutil.Member1); len(got) != 1 || !strings.Contains(got[0].Text, "直前に借りる人") {
			t.Errorf("後の人(member-1)に、直前の人が通知されるはず: %+v", got)
		}
	})

	t.Run("直したあとに前後に予約がなければ、通知しない(元の日時の近くの予約には通知しない)", func(t *testing.T) {
		e := testutil.NewEnv(t)
		r := e.SeedReservation(t, testutil.Member1, 1, 3)
		e.SeedReservation(t, testutil.Member2, 4, 5) // 元の日時の直後だが、直したあとは遠い
		if _, err := newReschedule(e).Execute(ctx, reservation.RescheduleInput{
			ReservationID: r.ID, MemberID: testutil.Member1, Start: e.After(20), End: e.After(22),
		}); err != nil {
			t.Fatal(err)
		}
		if len(e.Messenger.Sent) != 0 {
			t.Errorf("通知されないはず: %+v", e.Messenger.Sent)
		}
	})
}

func TestReschedule_キャンセル待ちへの空きの通知(t *testing.T) {
	ctx := context.Background()

	t.Run("日時を直して元の時間帯が空き、希望の時間帯が空いたキャンセル待ちの人に、空きが出たことが通知される", func(t *testing.T) {
		e := testutil.NewEnv(t)
		r := e.SeedReservation(t, testutil.Member1, 2, 4)
		e.SeedWaitlist(t, testutil.Member2, 3, 4)

		if _, err := newReschedule(e).Execute(ctx, reservation.RescheduleInput{
			ReservationID: r.ID, MemberID: testutil.Member1, Start: e.After(6), End: e.After(8),
		}); err != nil {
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

	t.Run("直したあとの時間帯が、希望の時間帯とまだ重なっていれば、通知しない", func(t *testing.T) {
		e := testutil.NewEnv(t)
		r := e.SeedReservation(t, testutil.Member1, 2, 4)
		e.SeedWaitlist(t, testutil.Member2, 3, 4)

		if _, err := newReschedule(e).Execute(ctx, reservation.RescheduleInput{
			ReservationID: r.ID, MemberID: testutil.Member1, Start: e.After(3), End: e.After(5),
		}); err != nil {
			t.Fatal(err)
		}

		if len(e.Notifier.Freed) != 0 {
			t.Errorf("通知しないはず: %+v", e.Notifier.Freed)
		}
	})

	t.Run("日時を直せなかったときは、通知しない", func(t *testing.T) {
		e := testutil.NewEnv(t)
		r := e.SeedReservation(t, testutil.Member1, 2, 4)
		e.SeedWaitlist(t, testutil.Member2, 3, 4)

		_, _ = newReschedule(e).Execute(ctx, reservation.RescheduleInput{ // 本人以外
			ReservationID: r.ID, MemberID: testutil.Member2, Start: e.After(6), End: e.After(8),
		})

		if len(e.Notifier.Freed) != 0 {
			t.Errorf("通知しないはず: %+v", e.Notifier.Freed)
		}
	})
}
