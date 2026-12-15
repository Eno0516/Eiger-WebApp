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

func newCreate(e *testutil.Env) *reservation.CreateUseCase {
	return reservation.NewCreate(e.Cars, e.Reservations, e.Members, e.Clock, e.IDs, e.Notifier)
}

func TestCreate(t *testing.T) {
	ctx := context.Background()

	t.Run("サークルのメンバーは車を予約でき、予約が保存される", func(t *testing.T) {
		e := testutil.NewEnv(t)
		got, err := newCreate(e).Execute(ctx, reservation.CreateInput{
			CarID: testutil.CarID, MemberID: testutil.Member1, Start: e.After(1), End: e.After(3),
		})
		if err != nil {
			t.Fatalf("予約できるはず: %v", err)
		}
		if got.ID == "" || got.Status != entity.StatusReserved || got.MemberID != testutil.Member1 || got.CircleID != testutil.CircleID {
			t.Errorf("予約の内容が想定と違う: %+v", got)
		}
		saved, err := e.Reservations.FindByID(ctx, got.ID)
		if err != nil || saved.ID != got.ID {
			t.Errorf("予約が保存されていない: %v", err)
		}
	})

	t.Run("サークルのメンバーでない人は予約できない", func(t *testing.T) {
		e := testutil.NewEnv(t)
		_, err := newCreate(e).Execute(ctx, reservation.CreateInput{
			CarID: testutil.CarID, MemberID: testutil.Outsider, Start: e.After(1), End: e.After(3),
		})
		if !errors.Is(err, domain.ErrNotMember) {
			t.Errorf("ErrNotMember を期待: %v", err)
		}
	})

	t.Run("存在しない車は予約できない", func(t *testing.T) {
		e := testutil.NewEnv(t)
		_, err := newCreate(e).Execute(ctx, reservation.CreateInput{
			CarID: "none", MemberID: testutil.Member1, Start: e.After(1), End: e.After(3),
		})
		if !errors.Is(err, domain.ErrNotFound) {
			t.Errorf("ErrNotFound を期待: %v", err)
		}
	})

	t.Run("期間が不正だと予約できない", func(t *testing.T) {
		e := testutil.NewEnv(t)
		_, err := newCreate(e).Execute(ctx, reservation.CreateInput{
			CarID: testutil.CarID, MemberID: testutil.Member1, Start: e.After(3), End: e.After(1),
		})
		if !errors.Is(err, domain.ErrInvalidPeriod) {
			t.Errorf("ErrInvalidPeriod を期待: %v", err)
		}
	})

	t.Run("現在時刻より前から始まる予約はできない", func(t *testing.T) {
		e := testutil.NewEnv(t)
		_, err := newCreate(e).Execute(ctx, reservation.CreateInput{
			CarID: testutil.CarID, MemberID: testutil.Member1, Start: e.After(-1), End: e.After(2),
		})
		if !errors.Is(err, domain.ErrPastPeriod) {
			t.Errorf("ErrPastPeriod を期待: %v", err)
		}
	})

	t.Run("同じ時間帯に別の予約があると予約できず、2 件目は保存されない", func(t *testing.T) {
		e := testutil.NewEnv(t)
		e.SeedReservation(t, testutil.Member2, 2, 4)
		_, err := newCreate(e).Execute(ctx, reservation.CreateInput{
			CarID: testutil.CarID, MemberID: testutil.Member1, Start: e.After(3), End: e.After(5),
		})
		if !errors.Is(err, domain.ErrReservationConflict) {
			t.Fatalf("ErrReservationConflict を期待: %v", err)
		}
		list, _ := e.Reservations.ListByCarInRange(ctx, testutil.CarID, e.Period(t, 0, 10))
		if len(list) != 1 {
			t.Errorf("予約は最初の 1 件だけのはず: %d 件", len(list))
		}
	})
}

func TestCreate_前後の予約への通知(t *testing.T) {
	ctx := context.Background()
	create := func(e *testutil.Env, member string, startH, endH int) {
		t.Helper()
		if _, err := newCreate(e).Execute(ctx, reservation.CreateInput{
			CarID: testutil.CarID, MemberID: member, Start: e.After(startH), End: e.After(endH),
		}); err != nil {
			t.Fatalf("予約できるはず: %v", err)
		}
	}

	t.Run("直後 3 時間以内に別の人の予約があると、先に借りる人には「次の人」、後の人には「直前の人」が通知される", func(t *testing.T) {
		e := testutil.NewEnv(t)
		e.SeedReservation(t, testutil.Member2, 14, 16)
		create(e, testutil.Member1, 10, 12)

		first := e.Notifier.To(testutil.Member1)
		if len(first) != 1 || first[0].OtherID != testutil.Member2 || !first[0].OtherIsNext ||
			!first[0].OtherStart.Equal(e.After(14)) || !first[0].OtherEnd.Equal(e.After(16)) || first[0].CarName != e.Car.Name {
			t.Errorf("先の人には、次の人(member-2 の 14〜16 時)が通知されるはず: %+v", first)
		}
		second := e.Notifier.To(testutil.Member2)
		if len(second) != 1 || second[0].OtherID != testutil.Member1 || second[0].OtherIsNext ||
			!second[0].OtherStart.Equal(e.After(10)) || !second[0].OtherEnd.Equal(e.After(12)) {
			t.Errorf("後の人には、直前の人(member-1 の 10〜12 時)が通知されるはず: %+v", second)
		}
	})

	t.Run("直前 3 時間以内に別の人の予約があると、新しく予約した人が「後の人」として双方に通知される", func(t *testing.T) {
		e := testutil.NewEnv(t)
		e.SeedReservation(t, testutil.Member2, 2, 4)
		create(e, testutil.Member1, 6, 8)

		if got := e.Notifier.To(testutil.Member2); len(got) != 1 || got[0].OtherID != testutil.Member1 || !got[0].OtherIsNext {
			t.Errorf("先の人(member-2)に、次の人が通知されるはず: %+v", got)
		}
		if got := e.Notifier.To(testutil.Member1); len(got) != 1 || got[0].OtherID != testutil.Member2 || got[0].OtherIsNext {
			t.Errorf("後の人(member-1)に、直前の人が通知されるはず: %+v", got)
		}
	})

	t.Run("前後 3 時間以内に予約がなければ、誰にも通知しない", func(t *testing.T) {
		e := testutil.NewEnv(t)
		e.SeedReservation(t, testutil.Member2, 20, 22)
		create(e, testutil.Member1, 10, 12)
		if len(e.Notifier.Sent) != 0 {
			t.Errorf("通知されないはず: %+v", e.Notifier.Sent)
		}
	})

	t.Run("前後の予約が同じ人のものなら、通知しない", func(t *testing.T) {
		e := testutil.NewEnv(t)
		e.SeedReservation(t, testutil.Member1, 14, 16)
		create(e, testutil.Member1, 10, 12)
		if len(e.Notifier.Sent) != 0 {
			t.Errorf("通知されないはず: %+v", e.Notifier.Sent)
		}
	})

	t.Run("キャンセル済みの予約は、前後にあっても通知の対象にならない", func(t *testing.T) {
		e := testutil.NewEnv(t)
		r := e.SeedReservation(t, testutil.Member2, 14, 16)
		if err := r.Cancel(testutil.Member2); err != nil {
			t.Fatal(err)
		}
		if err := e.Reservations.Save(ctx, r); err != nil {
			t.Fatal(err)
		}
		create(e, testutil.Member1, 10, 12)
		if len(e.Notifier.Sent) != 0 {
			t.Errorf("通知されないはず: %+v", e.Notifier.Sent)
		}
	})

	t.Run("予約に失敗したときは、通知しない", func(t *testing.T) {
		e := testutil.NewEnv(t)
		e.SeedReservation(t, testutil.Member2, 10, 12)
		_, err := newCreate(e).Execute(ctx, reservation.CreateInput{
			CarID: testutil.CarID, MemberID: testutil.Member1, Start: e.After(11), End: e.After(13),
		})
		if !errors.Is(err, domain.ErrReservationConflict) || len(e.Notifier.Sent) != 0 {
			t.Errorf("重複で失敗し、通知もされないはず: err=%v sent=%+v", err, e.Notifier.Sent)
		}
	})
}
