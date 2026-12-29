// Package entity は、イベントミニアプリの entity。
package entity

import (
	"net/url"
	"strings"
	"time"

	"github.com/enoro/eiger-webapp/miniapps/event/backend/internal/domain"
)

// Content は、管理者が決めるイベントの中身。作成と(今後の)編集で同じ規則を使う。
type Content struct {
	Title string
	// Date は「開催日」。時刻とタイムゾーンは持たない(Normalize で、その日の UTC 0 時にそろえる)。
	Date time.Time
	// Description は、告知用の説明。サークルのメンバー全員に見せる。
	Description string
	// ParticipantNotes は、参加可になった人にだけ見せる案内(集合場所・持ち物など)。
	ParticipantNotes string
	// LineGroupURL は、参加可になった人にだけ見せる LINE グループの URL。設定しないときは nil。
	LineGroupURL *string
}

// Normalize は、規則を検証し、整えた Content を返す。
func (c Content) Normalize() (Content, error) {
	c.Title = strings.TrimSpace(c.Title)
	if c.Title == "" {
		return Content{}, domain.ErrTitleRequired
	}
	if c.Date.IsZero() {
		return Content{}, domain.ErrDateRequired
	}
	y, m, d := c.Date.Date()
	c.Date = time.Date(y, m, d, 0, 0, 0, 0, time.UTC)

	if c.LineGroupURL != nil {
		u := strings.TrimSpace(*c.LineGroupURL)
		if u == "" {
			c.LineGroupURL = nil
		} else {
			parsed, err := url.Parse(u)
			if err != nil || parsed.Scheme != "https" || parsed.Host == "" {
				return Content{}, domain.ErrInvalidLineGroupURL
			}
			c.LineGroupURL = &u
		}
	}
	return c, nil
}

// Event は、サークルのイベント。ID は、推測されにくい値を採番する(URL に使うため)。
type Event struct {
	ID       string
	CircleID string
	Content
	// ConfirmedAt は、管理者がイベントを確定した日時。未確定なら nil。確定後は、申込・回答・参加者の更新・質問の変更ができない。
	ConfirmedAt *time.Time
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

// IsConfirmed は、確定済みかを返す。
func (e Event) IsConfirmed() bool { return e.ConfirmedAt != nil }
