package scheduler_test

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"time"

	"github.com/enoro/eiger-webapp/miniapps/event/backend/internal/scheduler"
)

func TestRun(t *testing.T) {
	t.Run("起動してすぐと、その後は一定の間隔で、繰り返し実行する", func(t *testing.T) {
		var n atomic.Int32
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		go scheduler.Run(ctx, 5*time.Millisecond, func(context.Context) error { n.Add(1); return nil })
		deadline := time.After(2 * time.Second)
		for n.Load() < 3 {
			select {
			case <-deadline:
				t.Fatalf("3 回以上実行されるはず: %d", n.Load())
			case <-time.After(time.Millisecond):
			}
		}
	})

	t.Run("実行がエラーになっても、止まらずに次の回を実行する", func(t *testing.T) {
		var n atomic.Int32
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		go scheduler.Run(ctx, 5*time.Millisecond, func(context.Context) error { n.Add(1); return errors.New("boom") })
		deadline := time.After(2 * time.Second)
		for n.Load() < 2 {
			select {
			case <-deadline:
				t.Fatalf("2 回以上実行されるはず: %d", n.Load())
			case <-time.After(time.Millisecond):
			}
		}
	})

	t.Run("実行が panic しても、止まらずに次の回を実行する", func(t *testing.T) {
		var n atomic.Int32
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		go scheduler.Run(ctx, 5*time.Millisecond, func(context.Context) error { n.Add(1); panic("boom") })
		deadline := time.After(2 * time.Second)
		for n.Load() < 2 {
			select {
			case <-deadline:
				t.Fatalf("2 回以上実行されるはず: %d", n.Load())
			case <-time.After(time.Millisecond):
			}
		}
	})

	t.Run("コンテキストが終わったら、Run が戻る", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		done := make(chan struct{})
		go func() { scheduler.Run(ctx, time.Hour, func(context.Context) error { return nil }); close(done) }()
		cancel()
		select {
		case <-done:
		case <-time.After(2 * time.Second):
			t.Fatal("Run が戻らない")
		}
	})
}
