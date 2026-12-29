package entity

import "time"

type AnnouncementStatus string

const (
	// AnnouncementScheduled は、送信待ち。
	AnnouncementScheduled AnnouncementStatus = "scheduled"
	// AnnouncementSent は、送信済み。変更も取り消しもできない。
	AnnouncementSent AnnouncementStatus = "sent"
	// AnnouncementCancelled は、取り消し済み。送られない。
	AnnouncementCancelled AnnouncementStatus = "cancelled"
)

// Announcement は、イベントの告知(タイトル・日付・イベントページの URL)を、指定した日時に
// サークルの LINE グループへ送る予約。文面は送信時に、そのときのイベントの内容から作る。
type Announcement struct {
	ID          string
	EventID     string
	ScheduledAt time.Time
	Status      AnnouncementStatus
	// SentAt は、送信した日時。送信済み以外は nil。
	SentAt    *time.Time
	CreatedAt time.Time
	UpdatedAt time.Time
}
