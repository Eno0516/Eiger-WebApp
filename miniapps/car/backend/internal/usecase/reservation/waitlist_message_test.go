package reservation_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/enoro/eiger-webapp/miniapps/car/backend/internal/testutil"
	"github.com/enoro/eiger-webapp/miniapps/car/backend/internal/usecase/port"
	"github.com/enoro/eiger-webapp/miniapps/car/backend/internal/usecase/reservation"
)

// 日本時間 12/20 10:00〜12:00。
var (
	msgStart = time.Date(2026, 12, 20, 1, 0, 0, 0, time.UTC)
	msgEnd   = time.Date(2026, 12, 20, 3, 0, 0, 0, time.UTC)
)

func TestWaitlistMessenger(t *testing.T) {
	ctx := context.Background()

	t.Run("予約者への通知は、予約者に、車名と予約の日時(日本時間)と、キャンセル待ちがいることを送る", func(t *testing.T) {
		m := &testutil.FakeMessenger{}
		reservation.NewWaitlistMessenger(m).NotifyWaitlisted(ctx, port.WaitlistNotice{
			HolderMemberID: "holder", CarName: "サークルカー", Start: msgStart, End: msgEnd,
		})

		sent := m.To("holder")
		if len(m.Sent) != 1 || len(sent) != 1 {
			t.Fatalf("holder に 1 件だけ送るはず: %+v", m.Sent)
		}
		for _, want := range []string{"サークルカー", "12/20 10:00", "12/20 12:00", "キャンセル待ち"} {
			if !strings.Contains(sent[0].Text, want) {
				t.Errorf("本文に %q が含まれるはず: %q", want, sent[0].Text)
			}
		}
	})

	t.Run("空きの通知は、キャンセル待ちの人に、車名と希望の日時(日本時間)と、空きが出たことを送る", func(t *testing.T) {
		m := &testutil.FakeMessenger{}
		reservation.NewWaitlistMessenger(m).NotifyFreed(ctx, port.FreedNotice{
			WaiterMemberID: "waiter", CarName: "サークルカー", Start: msgStart, End: msgEnd,
		})

		sent := m.To("waiter")
		if len(m.Sent) != 1 || len(sent) != 1 {
			t.Fatalf("waiter に 1 件だけ送るはず: %+v", m.Sent)
		}
		for _, want := range []string{"サークルカー", "12/20 10:00", "12/20 12:00", "空きが出ました"} {
			if !strings.Contains(sent[0].Text, want) {
				t.Errorf("本文に %q が含まれるはず: %q", want, sent[0].Text)
			}
		}
	})
}
