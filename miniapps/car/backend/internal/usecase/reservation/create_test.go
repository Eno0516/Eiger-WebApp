package reservation_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/enoro/eiger-webapp/miniapps/car/backend/internal/domain"
	"github.com/enoro/eiger-webapp/miniapps/car/backend/internal/domain/entity"
	"github.com/enoro/eiger-webapp/miniapps/car/backend/internal/testutil"
	"github.com/enoro/eiger-webapp/miniapps/car/backend/internal/usecase/reservation"
)

func newCreate(e *testutil.Env) *reservation.CreateUseCase {
	return reservation.NewCreate(e.Cars, e.Reservations, e.Members, e.Clock, e.IDs, reservation.NewAdjacentNotifier(e.Reservations, e.Names, e.Grades, e.Messenger))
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

	// 現在時刻は 2026-12-01 09:00 UTC(JST 18:00)なので、After(14)〜After(16) は JST 12/2 08:00〜10:00。
	t.Run("直後 3 時間以内に別の人の予約があると、先に借りる人には「次の予約者」の名前・学年・時間が通知される", func(t *testing.T) {
		e := testutil.NewEnv(t)
		e.SeedReservation(t, testutil.Member2, 14, 16)
		create(e, testutil.Member1, 10, 12)

		got := e.Messenger.To(testutil.Member1)
		if len(got) != 1 {
			t.Fatalf("先に借りる人に 1 通届くはず: %+v", got)
		}
		for _, want := range []string{"サークルカー", "次に借りる人が3時間以内に存在します", "次回予約者 : はなこ B2", "12/2 08:00 〜 12/2 10:00"} {
			if !strings.Contains(got[0].Text, want) {
				t.Errorf("本文に %q が必要: %s", want, got[0].Text)
			}
		}
	})

	t.Run("直後 3 時間以内に別の人の予約があると、後に借りる人には「直前の予約者」の名前・時間が通知される", func(t *testing.T) {
		e := testutil.NewEnv(t)
		e.SeedReservation(t, testutil.Member2, 14, 16)
		create(e, testutil.Member1, 10, 12)

		got := e.Messenger.To(testutil.Member2)
		if len(got) != 1 {
			t.Fatalf("後に借りる人に 1 通届くはず: %+v", got)
		}
		for _, want := range []string{"直前に借りる人が3時間以内に存在します", "直前の予約者 : たろう\n", "12/2 04:00 〜 12/2 06:00"} {
			if !strings.Contains(got[0].Text, want) {
				t.Errorf("本文に %q が必要(学年が無い人は名前だけ): %s", want, got[0].Text)
			}
		}
	})

	t.Run("直前 3 時間以内に別の人の予約があると、新しく予約した人が「後の人」として双方に通知される", func(t *testing.T) {
		e := testutil.NewEnv(t)
		e.SeedReservation(t, testutil.Member2, 2, 4)
		create(e, testutil.Member1, 6, 8)

		if got := e.Messenger.To(testutil.Member2); len(got) != 1 || !strings.Contains(got[0].Text, "次に借りる人") {
			t.Errorf("先の人(member-2)に、次の人が通知されるはず: %+v", got)
		}
		if got := e.Messenger.To(testutil.Member1); len(got) != 1 || !strings.Contains(got[0].Text, "直前に借りる人") {
			t.Errorf("後の人(member-1)に、直前の人が通知されるはず: %+v", got)
		}
	})

	t.Run("ちょうど 3 時間空いている予約も、通知の対象になる(直前も直後も)", func(t *testing.T) {
		e := testutil.NewEnv(t)
		e.SeedReservation(t, testutil.Member2, 4, 7)   // 直前: 7 時 → 10 時で 3 時間
		e.SeedReservation(t, testutil.Member2, 15, 17) // 直後: 12 時 → 15 時で 3 時間
		create(e, testutil.Member1, 10, 12)
		if got := e.Messenger.To(testutil.Member1); len(got) != 2 {
			t.Errorf("直前と直後の 2 件が通知されるはず: %+v", got)
		}
	})

	t.Run("前後 3 時間以内に予約がなければ、誰にも通知しない", func(t *testing.T) {
		e := testutil.NewEnv(t)
		e.SeedReservation(t, testutil.Member2, 20, 22)
		create(e, testutil.Member1, 10, 12)
		if len(e.Messenger.Sent) != 0 {
			t.Errorf("通知されないはず: %+v", e.Messenger.Sent)
		}
	})

	t.Run("前後の予約が同じ人のものなら、通知しない", func(t *testing.T) {
		e := testutil.NewEnv(t)
		e.SeedReservation(t, testutil.Member1, 14, 16)
		create(e, testutil.Member1, 10, 12)
		if len(e.Messenger.Sent) != 0 {
			t.Errorf("通知されないはず: %+v", e.Messenger.Sent)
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
		if len(e.Messenger.Sent) != 0 {
			t.Errorf("通知されないはず: %+v", e.Messenger.Sent)
		}
	})

	t.Run("予約に失敗したときは、通知しない", func(t *testing.T) {
		e := testutil.NewEnv(t)
		e.SeedReservation(t, testutil.Member2, 10, 12)
		_, err := newCreate(e).Execute(ctx, reservation.CreateInput{
			CarID: testutil.CarID, MemberID: testutil.Member1, Start: e.After(11), End: e.After(13),
		})
		if !errors.Is(err, domain.ErrReservationConflict) || len(e.Messenger.Sent) != 0 {
			t.Errorf("重複で失敗し、通知もされないはず: err=%v sent=%+v", err, e.Messenger.Sent)
		}
	})
}
