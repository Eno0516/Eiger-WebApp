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
