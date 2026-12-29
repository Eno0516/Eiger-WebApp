package event_test

import (
	"context"
	"errors"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/enoro/eiger-webapp/miniapps/event/backend/internal/domain/entity"
	"github.com/enoro/eiger-webapp/miniapps/event/backend/internal/testutil"
	"github.com/enoro/eiger-webapp/miniapps/event/backend/internal/usecase/event"
)

// mutableClock は、テストの途中で時刻を進められる時計。
type mutableClock struct {
	mu sync.Mutex
	T  time.Time
}

func (c *mutableClock) Now() time.Time { c.mu.Lock(); defer c.mu.Unlock(); return c.T }
func (c *mutableClock) Advance(d time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.T = c.T.Add(d)
}

const eventBaseURL = "https://app.example.com"

// sendEnv は、イベント e1(「忘年会」)があり、現在時刻 2026-12-01 09:00 UTC の状態。送信は fake に記録される。
type sendEnv struct {
	*announcementEnv
	Clock  *mutableClock
	Sender *testutil.FakeGroupSender
}

func newSendEnv(t *testing.T) *sendEnv {
	a := newAnnouncementEnv(t)
	return &sendEnv{announcementEnv: a, Clock: &mutableClock{T: a.Env.Clock.T}, Sender: &testutil.FakeGroupSender{}}
}

// scheduledAt に送る予約を、直接保存する(登録の規則は、登録のテストで確かめている)。
func (s *sendEnv) addAnnouncement(t *testing.T, id string, scheduledAt time.Time) {
	t.Helper()
	err := s.Announcements.Create(context.Background(), entity.Announcement{
		ID: id, EventID: eventID, ScheduledAt: scheduledAt, Status: entity.AnnouncementScheduled,
		CreatedAt: s.Clock.T, UpdatedAt: s.Clock.T,
	})
	if err != nil {
		t.Fatal(err)
	}
}

func (s *sendEnv) run() (event.SendReport, error) {
	return event.NewSendDueAnnouncements(s.Events, s.Announcements, s.Sender, s.Clock, eventBaseURL).Execute(context.Background())
}

func (s *sendEnv) status(id string) entity.Announcement {
	a, _ := s.Announcements.FindByID(context.Background(), id)
	return a
}

func TestSendDueAnnouncements(t *testing.T) {
	t.Run("正常系", func(t *testing.T) {
		t.Run("送信時刻より前の予約は、送らない", func(t *testing.T) {
			s := newSendEnv(t)
			s.addAnnouncement(t, "a1", s.Clock.T.Add(time.Minute))
			if _, err := s.run(); err != nil {
				t.Fatal(err)
			}
			if len(s.Sender.Sent) != 0 || s.status("a1").Status != entity.AnnouncementScheduled {
				t.Errorf("送信 = %d 件, 状態 = %v", len(s.Sender.Sent), s.status("a1").Status)
			}
		})

		t.Run("送信時刻を過ぎた予約を、サークルのグループへ、タイトル・日付・イベントページの URL つきで送り、送信済みにする", func(t *testing.T) {
			s := newSendEnv(t)
			s.addAnnouncement(t, "a1", s.Clock.T.Add(-time.Minute))
			if _, err := s.run(); err != nil {
				t.Fatal(err)
			}
			if len(s.Sender.Sent) != 1 || s.Sender.Sent[0].CircleID != testutil.CircleID {
				t.Fatalf("送信 = %+v", s.Sender.Sent)
			}
			text := s.Sender.Sent[0].Text
			for _, want := range []string{"忘年会", "2026年12月20日", eventBaseURL + "/events/" + eventID} {
				if !strings.Contains(text, want) {
					t.Errorf("文面に %q が無い: %q", want, text)
				}
			}
			got := s.status("a1")
			if got.Status != entity.AnnouncementSent || got.SentAt == nil || !got.SentAt.Equal(s.Clock.T) {
				t.Errorf("予約 = %+v", got)
			}
		})

		t.Run("送ったあとに何度実行しても、同じ予約を二重に送らない", func(t *testing.T) {
			s := newSendEnv(t)
			s.addAnnouncement(t, "a1", s.Clock.T.Add(-time.Minute))
			_, _ = s.run()
			s.Clock.Advance(time.Hour)
			_, _ = s.run()
			if len(s.Sender.Sent) != 1 {
				t.Errorf("送信 = %d 件", len(s.Sender.Sent))
			}
		})

		t.Run("同時に 2 つの実行が走っても、二重に送らない", func(t *testing.T) {
			s := newSendEnv(t)
			s.addAnnouncement(t, "a1", s.Clock.T.Add(-time.Minute))
			var wg sync.WaitGroup
			for i := 0; i < 8; i++ {
				wg.Add(1)
				go func() { defer wg.Done(); _, _ = s.run() }()
			}
			wg.Wait()
			if len(s.Sender.Sent) != 1 {
				t.Errorf("送信 = %d 件", len(s.Sender.Sent))
			}
		})

		t.Run("取り消した予約は、時刻を過ぎても送らない", func(t *testing.T) {
			s := newSendEnv(t)
			s.addAnnouncement(t, "a1", s.Clock.T.Add(-time.Minute))
			_ = s.Announcements.Cancel(context.Background(), "a1", s.Clock.T)
			_, _ = s.run()
			if len(s.Sender.Sent) != 0 {
				t.Errorf("送信 = %d 件", len(s.Sender.Sent))
			}
		})
	})

	t.Run("失敗と再試行", func(t *testing.T) {
		t.Run("送信に失敗したら、失敗の理由と回数を記録し、送信待ちのまま残す", func(t *testing.T) {
			s := newSendEnv(t)
			s.addAnnouncement(t, "a1", s.Clock.T.Add(-time.Minute))
			s.Sender.Err = errors.New("push failed: 429")
			report, err := s.run()
			got := s.status("a1")
			if err != nil || report.Failed != 1 || got.Status != entity.AnnouncementScheduled || got.Attempts != 1 || !strings.Contains(got.LastError, "429") {
				t.Errorf("err = %v, report = %+v, 予約 = %+v", err, report, got)
			}
		})

		t.Run("再試行の間隔が過ぎるまでは、もう一度送らない。過ぎたら再試行し、成功すれば送信済みになる", func(t *testing.T) {
			s := newSendEnv(t)
			s.addAnnouncement(t, "a1", s.Clock.T.Add(-time.Minute))
			s.Sender.Err = errors.New("down")
			_, _ = s.run()
			s.Sender.Err = nil
			s.Clock.Advance(event.RetryInterval - time.Second)
			_, _ = s.run()
			if len(s.Sender.Sent) != 0 {
				t.Fatalf("間隔の前は送らないはず: %d 件", len(s.Sender.Sent))
			}
			s.Clock.Advance(2 * time.Second)
			_, _ = s.run()
			got := s.status("a1")
			if len(s.Sender.Sent) != 1 || got.Status != entity.AnnouncementSent {
				t.Errorf("送信 = %d 件, 状態 = %v", len(s.Sender.Sent), got.Status)
			}
		})

		t.Run("決められた回数まで失敗したら、送信失敗にして、それ以上は送らない", func(t *testing.T) {
			s := newSendEnv(t)
			s.addAnnouncement(t, "a1", s.Clock.T.Add(-time.Minute))
			s.Sender.Err = errors.New("down")
			for i := 0; i < event.MaxAttempts+2; i++ {
				_, _ = s.run()
				s.Clock.Advance(event.RetryInterval + time.Second)
			}
			got := s.status("a1")
			if got.Status != entity.AnnouncementFailed || got.Attempts != event.MaxAttempts || s.Sender.Calls != event.MaxAttempts {
				t.Errorf("状態 = %v, 試行 = %d, 送信の呼び出し = %d", got.Status, got.Attempts, s.Sender.Calls)
			}
		})

		t.Run("1 件が失敗しても、ほかの予約は送る", func(t *testing.T) {
			s := newSendEnv(t)
			s.addAnnouncement(t, "a1", s.Clock.T.Add(-2*time.Minute))
			s.addAnnouncement(t, "a2", s.Clock.T.Add(-time.Minute))
			s.Sender.FailFirst = 1
			report, _ := s.run()
			if report.Sent != 1 || report.Failed != 1 || s.status("a2").Status != entity.AnnouncementSent {
				t.Errorf("report = %+v, a2 = %v", report, s.status("a2").Status)
			}
		})
	})

	t.Run("日時を変えた予約は、失敗の記録を引きずらず、新しい日時から送る", func(t *testing.T) {
		s := newSendEnv(t)
		s.addAnnouncement(t, "a1", s.Clock.T.Add(-time.Minute))
		s.Sender.Err = errors.New("down")
		_, _ = s.run()
		if err := s.Announcements.Reschedule(context.Background(), "a1", s.Clock.T.Add(time.Hour), s.Clock.T); err != nil {
			t.Fatal(err)
		}
		got := s.status("a1")
		if got.Attempts != 0 || got.LastError != "" {
			t.Errorf("予約 = %+v", got)
		}
	})
}
