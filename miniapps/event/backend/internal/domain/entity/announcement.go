package entity

import "time"

type AnnouncementStatus string

const (
	// AnnouncementScheduled は、送信待ち(送信に失敗して、再試行を待っているものを含む)。
	AnnouncementScheduled AnnouncementStatus = "scheduled"
	// AnnouncementSent は、送信済み。変更も取り消しもできない。
	AnnouncementSent AnnouncementStatus = "sent"
	// AnnouncementCancelled は、取り消し済み。送られない。
	AnnouncementCancelled AnnouncementStatus = "cancelled"
	// AnnouncementFailed は、決められた回数まで送信に失敗し、あきらめたもの。送られない。変更も取り消しもできない。
	AnnouncementFailed AnnouncementStatus = "failed"
)

// Announcement は、イベントの告知(タイトル・日付・イベントページの URL)を、指定した日時に
// サークルの LINE グループへ送る予約。文面は送信時に、そのときのイベントの内容から作る。
type Announcement struct {
	ID          string
	EventID     string
	ScheduledAt time.Time
	Status      AnnouncementStatus
	// SentAt は、送信した日時。送信済み以外は nil。
	SentAt *time.Time
	// Attempts は、送信を試みた回数(失敗も含む)。日時を変えると 0 に戻る。
	Attempts int
	// LastError は、直近の送信の失敗の理由(運用で調べる用。利用者には見せない)。失敗が無ければ空。
	LastError string
	CreatedAt time.Time
	UpdatedAt time.Time
}
