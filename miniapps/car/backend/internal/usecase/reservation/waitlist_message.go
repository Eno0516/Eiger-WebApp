package reservation

import (
	"context"
	"fmt"
	"time"

	"github.com/enoro/eiger-webapp/miniapps/car/backend/internal/usecase/port"
)

// WaitlistMessenger は、キャンセル待ちの通知(port.WaitlistNotifier)の文面を作り、port.Messenger で本人に送る。
type WaitlistMessenger struct {
	messenger port.Messenger
}

func NewWaitlistMessenger(messenger port.Messenger) *WaitlistMessenger {
	return &WaitlistMessenger{messenger: messenger}
}

var _ port.WaitlistNotifier = (*WaitlistMessenger)(nil)

// NotifyWaitlisted は、先に予約している人に、その予約にキャンセル待ちがいることを伝える。
func (m *WaitlistMessenger) NotifyWaitlisted(ctx context.Context, n port.WaitlistNotice) {
	m.messenger.Send(ctx, n.HolderMemberID, fmt.Sprintf(
		"【%s】%s のご予約に、キャンセル待ちの方がいます。\nご都合が変わった場合は、お早めにキャンセルしていただけると助かります。",
		n.CarName, jstRange(n.Start, n.End),
	))
}

// NotifyFreed は、キャンセル待ちしている人に、希望の時間帯に空きが出たことを伝える。
func (m *WaitlistMessenger) NotifyFreed(ctx context.Context, n port.FreedNotice) {
	m.messenger.Send(ctx, n.WaiterMemberID, fmt.Sprintf(
		"【%s】キャンセル待ちしていた %s に空きが出ました。\n先着順のため、ご希望の場合はお早めに予約してください。",
		n.CarName, jstRange(n.Start, n.End),
	))
}

func jstRange(start, end time.Time) string {
	return fmt.Sprintf("%s 〜 %s", start.In(jst).Format("1/2 15:04"), end.In(jst).Format("1/2 15:04"))
}
