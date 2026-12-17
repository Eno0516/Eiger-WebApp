package port

import "context"

// Messenger は、メンバー本人にメッセージを送る。宛先の解決と送信手段(LINE など)は、実装する側(本体)が持つ。
// 文面は、送る側(ミニアプリ)が決める。
// 通知は付随的なもので、失敗しても予約そのものは成功させる。そのためエラーは返さず、失敗の扱いは実装が持つ。
type Messenger interface {
	Send(ctx context.Context, memberID, text string)
}

// NopMessenger は何も送らない。
type NopMessenger struct{}

func (NopMessenger) Send(context.Context, string, string) {}
