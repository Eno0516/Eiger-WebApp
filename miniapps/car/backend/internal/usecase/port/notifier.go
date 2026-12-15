package port

import (
	"context"
	"time"
)

// AdjacentNotice は、「同じ車の前後 3 時間以内に別の予約がある」ことを、片方の予約者に伝える内容。
// 宛先の解決(LINE など)と文面は、通知を実装する側(本体)が持つ。
type AdjacentNotice struct {
	CarName     string
	RecipientID string // 通知を受け取る人
	OtherID     string // もう一方の予約者
	// OtherIsNext が true なら、もう一方は受け取る人の「次」に借りる人。false なら「直前」に借りる人。
	OtherIsNext bool
	OtherStart  time.Time
	OtherEnd    time.Time
}

// AdjacentNotifier は、前後の予約がある旨を通知する。
// 通知は付随的なもので、失敗しても予約そのものは成功させる。そのためエラーは返さず、失敗の扱いは実装が持つ。
type AdjacentNotifier interface {
	NotifyAdjacent(ctx context.Context, notice AdjacentNotice)
}

// NopNotifier は何も送らない。
type NopNotifier struct{}

func (NopNotifier) NotifyAdjacent(context.Context, AdjacentNotice) {}
