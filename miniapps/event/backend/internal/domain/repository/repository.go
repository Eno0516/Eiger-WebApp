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
	FindByID(ctx context.Context, id string) (entity.Event, error)
	// ListByCircle は、サークルのイベントを、日付の新しい順(同じ日付なら ID 順)で返す。
	ListByCircle(ctx context.Context, circleID string) ([]entity.Event, error)
}

// DefaultQuestionRepository は、サークルの標準の質問。
type DefaultQuestionRepository interface {
	// List は、サークルの標準の質問を、設定した順で返す。未設定なら空。
	List(ctx context.Context, circleID string) ([]entity.QuestionDraft, error)
	// Replace は、サークルの標準の質問を、まるごと置き換える。置き換えは、すべて入るか、まったく入らないかのどちらか。
	Replace(ctx context.Context, circleID string, questions []entity.QuestionDraft) error
}

// EventQuestionRepository は、イベントの質問。
type EventQuestionRepository interface {
	// ListByEvent は、イベントの質問を、設定した順で返す。無ければ空。
	ListByEvent(ctx context.Context, eventID string) ([]entity.Question, error)
	// Replace は、イベントの質問を、まるごと置き換える。置き換えは、すべて入るか、まったく入らないかのどちらか。
	Replace(ctx context.Context, eventID string, questions []entity.Question) error
}
