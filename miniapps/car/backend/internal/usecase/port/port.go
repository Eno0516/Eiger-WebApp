// Package port は、usecase が必要とする、時計・ID 採番・通知の抽象。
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

// WaitlistNotice は、「あなたの予約にキャンセル待ちが入った」ことを、先に予約している人に伝える内容。
type WaitlistNotice struct {
	HolderMemberID string    // 通知の宛先(先に予約している人)
	CarName        string    // 予約している車の名前
	Start          time.Time // 先に入っている予約の期間
	End            time.Time
}

// FreedNotice は、「キャンセル待ちしていた時間帯に空きが出た」ことを、キャンセル待ちしている人に伝える内容。
type FreedNotice struct {
	WaiterMemberID string    // 通知の宛先(キャンセル待ちしている人)
	CarName        string    // キャンセル待ちしていた車の名前
	Start          time.Time // キャンセル待ちで希望していた期間
	End            time.Time
}

// WaitlistNotifier は、キャンセル待ちの通知(実装は本体が渡す。LINE の Messaging API など)。
//
// 通知は付随的なもので、失敗しても申請やキャンセルそのものは成功させる。
// そのためエラーは返さず、失敗の扱い(ログなど)は実装が持つ。
type WaitlistNotifier interface {
	NotifyWaitlisted(ctx context.Context, notice WaitlistNotice)
	NotifyFreed(ctx context.Context, notice FreedNotice)
}

// NopWaitlistNotifier は何も送らない。通知の設定がないとき(開発・テスト)に使う。
type NopWaitlistNotifier struct{}

func (NopWaitlistNotifier) NotifyWaitlisted(context.Context, WaitlistNotice) {}
func (NopWaitlistNotifier) NotifyFreed(context.Context, FreedNotice)         {}
