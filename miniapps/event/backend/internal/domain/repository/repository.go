// Package repository は、永続化の interface を定義する。実装は internal/repository(memory / postgres)に置く。
// 見つからない場合は、domain.ErrNotFound を返す。
package repository

import (
	"context"

	"github.com/enoro/eiger-webapp/miniapps/event/backend/internal/domain/entity"
)

type EventRepository interface {
	// Save は、イベントを保存する。同じ ID があれば、中身を更新する(サークルと作成日時は変えない)。
	Save(ctx context.Context, e entity.Event) error
	// ListByCircle は、サークルのイベントを、日付の新しい順(同じ日付なら ID 順)で返す。
	ListByCircle(ctx context.Context, circleID string) ([]entity.Event, error)
}
