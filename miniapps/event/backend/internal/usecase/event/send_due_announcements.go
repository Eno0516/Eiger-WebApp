package event

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/enoro/eiger-webapp/miniapps/event/backend/internal/domain/entity"
	"github.com/enoro/eiger-webapp/miniapps/event/backend/internal/domain/repository"
	"github.com/enoro/eiger-webapp/miniapps/event/backend/internal/usecase/port"
)

const (
	// MaxAttempts は、1 つの予約を送ろうとする回数の上限(最初の送信を含む)。
	MaxAttempts = 3
	// RetryInterval は、失敗してから再試行するまでの間隔。確保した実行が落ちたときに、別の実行が引き継ぐまでの待ちも兼ねる。
	RetryInterval = 5 * time.Minute
	// batchSize は、1 回の実行で確保する予約の最大数。
	batchSize = 20
)

// SendReport は、1 回の実行の結果。
type SendReport struct {
	Sent   int
	Failed int
}

type SendDueAnnouncementsUseCase struct {
	events  repository.EventRepository
	anns    repository.AnnouncementRepository
	sender  port.GroupSender
	clock   port.Clock
	baseURL string
}

// NewSendDueAnnouncements の baseURL は、イベントページの URL の元(例: https://app.example.com。末尾の / は付けても付けなくてもよい)。
func NewSendDueAnnouncements(events repository.EventRepository, anns repository.AnnouncementRepository, sender port.GroupSender, clock port.Clock, baseURL string) *SendDueAnnouncementsUseCase {
	return &SendDueAnnouncementsUseCase{events: events, anns: anns, sender: sender, clock: clock, baseURL: strings.TrimRight(baseURL, "/")}
}

// Execute は、送信する番になった予約を、サークルの LINE グループへ送る。定期的に呼ばれる。
// 予約は先に確保してから送るので、同時に走る実行や複数のインスタンスが、同じ予約を二重に送らない。
// 1 件の失敗は、その予約の記録にとどめ、ほかの予約の送信は続ける。
func (uc *SendDueAnnouncementsUseCase) Execute(ctx context.Context) (SendReport, error) {
	due, err := uc.anns.ClaimDue(ctx, uc.clock.Now(), RetryInterval, MaxAttempts, batchSize)
	if err != nil {
		return SendReport{}, err
	}
	var report SendReport
	for _, a := range due {
		if err := uc.sendOne(ctx, a); err != nil {
			report.Failed++
			giveUp := a.Attempts >= MaxAttempts
			if rerr := uc.anns.RecordFailure(ctx, a.ID, err.Error(), giveUp, uc.clock.Now()); rerr != nil {
				return report, fmt.Errorf("失敗の記録: %w", rerr)
			}
			continue
		}
		report.Sent++
		if err := uc.anns.MarkSent(ctx, a.ID, uc.clock.Now()); err != nil {
			return report, fmt.Errorf("送信済みの記録: %w", err)
		}
	}
	return report, nil
}

func (uc *SendDueAnnouncementsUseCase) sendOne(ctx context.Context, a entity.Announcement) error {
	e, err := uc.events.FindByID(ctx, a.EventID)
	if err != nil {
		return fmt.Errorf("イベントを取得できない: %w", err)
	}
	return uc.sender.SendToGroup(ctx, e.CircleID, uc.text(e))
}

// text は、告知の文面。送信時のイベントの内容から作る。
func (uc *SendDueAnnouncementsUseCase) text(e entity.Event) string {
	return fmt.Sprintf("【%s】\n開催日: %d年%d月%d日\n詳細・参加の申込はこちら\n%s/events/%s",
		e.Title, e.Date.Year(), int(e.Date.Month()), e.Date.Day(), uc.baseURL, e.ID)
}
