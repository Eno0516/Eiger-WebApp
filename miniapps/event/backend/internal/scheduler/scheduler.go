// Package scheduler は、一定の間隔で処理を繰り返し実行する(サービスは分けず、1 つのバイナリの中で動かす)。
package scheduler

import (
	"context"
	"log/slog"
	"time"
)

// Run は、起動してすぐに 1 回、その後は interval ごとに、tick を実行する。ctx が終わるまで戻らない。
// tick のエラーや panic は、ログに残して、次の回に進む(1 回の失敗で止めない)。
// 前の回が終わる前に、次の回が始まることはない。
func Run(ctx context.Context, interval time.Duration, tick func(ctx context.Context) error) {
	runOnce(ctx, tick)
	t := time.NewTicker(interval)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			runOnce(ctx, tick)
		}
	}
}

func runOnce(ctx context.Context, tick func(ctx context.Context) error) {
	defer func() {
		if r := recover(); r != nil {
			slog.ErrorContext(ctx, "イベント: 定期実行が panic した", "panic", r)
		}
	}()
	if err := tick(ctx); err != nil {
		slog.ErrorContext(ctx, "イベント: 定期実行に失敗した", "error", err)
	}
}
