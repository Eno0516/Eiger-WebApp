// Package port は、usecase が必要とする、時計と ID 採番の抽象。
package port

import (
	"context"
	"time"
)

type Clock interface {
	Now() time.Time
}

type IDGenerator interface {
	NewID() string
}

// Applications は、イベントに参加申込が入っているかを答える。申込の保存は別の機能(参加申込)が持つため、interface だけを定義する。
type Applications interface {
	HasApplications(ctx context.Context, eventID string) (bool, error)
}

// Nicknames は、メンバーの、アプリ内のあだ名(本名ではない)を答える。名前は本体が持つため、interface だけを定義する。
// 返す map に無いメンバーは、あだ名が分からないものとして扱う。
type Nicknames interface {
	DisplayNames(ctx context.Context, memberIDs []string) (map[string]string, error)
}

// Messenger は、メンバー本人にメッセージを送る。宛先の解決と送信手段(LINE など)は、実装する側(本体)が持つ。文面は、送る側(ミニアプリ)が決める。
// 通知は付随的なもので、失敗しても元の処理は成功させる。そのためエラーは返さず、失敗の扱いは実装が持つ。
type Messenger interface {
	Send(ctx context.Context, memberID, text string)
}

// NopMessenger は何も送らない。
type NopMessenger struct{}

func (NopMessenger) Send(context.Context, string, string) {}

// LineGroups は、サークルの LINE グループが連携済みかを答える。連携は本体が持つため、interface だけを定義する。
type LineGroups interface {
	IsLinked(ctx context.Context, circleID string) (bool, error)
}

// GroupSender は、サークルの LINE グループへメッセージを送る。グループの特定と送信手段は、実装する側(本体)が持つ。
// 送れなかったときは、エラーを返す(呼び出し側が、記録と再試行を行う)。
type GroupSender interface {
	SendToGroup(ctx context.Context, circleID, text string) error
}
