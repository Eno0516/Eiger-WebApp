// Package repository は、永続化の interface を定義する。実装は internal/repository(memory / postgres)に置く。
// 見つからない場合は、domain.ErrNotFound を返す。
package repository

import (
	"context"
	"time"

	"github.com/enoro/eiger-webapp/miniapps/event/backend/internal/domain/entity"
)

type EventRepository interface {
	// Save は、イベントを保存する。同じ ID があれば、中身を更新する(サークルと作成日時は変えない)。
	Save(ctx context.Context, e entity.Event) error
	FindByID(ctx context.Context, id string) (entity.Event, error)
	// Confirm は、イベントを確定する(確定日時を付ける)。存在しなければ domain.ErrNotFound、
	// すでに確定していれば domain.ErrEventConfirmed(確定日時は変えない)。確認と更新は不可分に行う。
	Confirm(ctx context.Context, id string, at time.Time) error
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

// ParticipationRepository は、参加申込。
type ParticipationRepository interface {
	// Create は、参加申込を保存する。同じ人が同じイベントに申込済みなら、domain.ErrAlreadyApplied を返す。
	Create(ctx context.Context, p entity.Participation) error
	// Find は、1 人の申込を返す。申し込んでいなければ、domain.ErrNotFound。
	Find(ctx context.Context, eventID, userID string) (entity.Participation, error)
	// UpdateAnswers は、回答だけを置き換える(状態は変えない)。申し込んでいなければ、domain.ErrNotFound。
	UpdateAnswers(ctx context.Context, eventID, userID string, answers map[string][]string, at time.Time) error
	// UpdateStatuses は、複数人の状態を一度に変える(回答と申込日時は変えない)。
	// 対象に、申し込んでいない人が 1 人でもいれば、誰も変えずに domain.ErrNotFound を返す。
	UpdateStatuses(ctx context.Context, eventID string, userIDs []string, status entity.ParticipationStatus, at time.Time) error
	// Delete は、申込を取り消す(無ければ何もしない)。
	Delete(ctx context.Context, eventID, userID string) error
	// ListByEvent は、イベントの申込を、申し込んだ順(同時刻なら userID 順)で返す。
	ListByEvent(ctx context.Context, eventID string) ([]entity.Participation, error)
	// HasApplications は、イベントに申込が 1 件でもあるかを返す(port.Applications を満たす)。
	HasApplications(ctx context.Context, eventID string) (bool, error)
}

// AnnouncementRepository は、LINE グループへの告知の予約。
type AnnouncementRepository interface {
	Create(ctx context.Context, a entity.Announcement) error
	// FindByID は、予約を返す。無ければ domain.ErrNotFound。
	FindByID(ctx context.Context, id string) (entity.Announcement, error)
	// ListByEvent は、イベントの予約を、送信予定日時の早い順(同じなら ID 順)で返す。取り消し済みも含む。
	ListByEvent(ctx context.Context, eventID string) ([]entity.Announcement, error)
	// Reschedule は、送信予定日時を変える。送信待ち(scheduled)の予約だけが対象で、
	// 送信済み・取り消し済みなら domain.ErrNotScheduled、無ければ domain.ErrNotFound。確認と更新は不可分に行う。
	Reschedule(ctx context.Context, id string, at, now time.Time) error
	// Cancel は、予約を取り消す。対象と失敗の条件は Reschedule と同じ。
	Cancel(ctx context.Context, id string, now time.Time) error
}
