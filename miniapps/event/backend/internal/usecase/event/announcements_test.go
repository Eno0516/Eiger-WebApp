package event_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/enoro/eiger-webapp/miniapps/event/backend/internal/domain"
	"github.com/enoro/eiger-webapp/miniapps/event/backend/internal/domain/entity"
	"github.com/enoro/eiger-webapp/miniapps/event/backend/internal/testutil"
	"github.com/enoro/eiger-webapp/miniapps/event/backend/internal/usecase/event"
)

// announcementEnv は、イベント e1(circle-1)がある状態。現在時刻は 2026-12-01 09:00 UTC。
type announcementEnv struct {
	*testutil.Env
}

const eventID = "e1"

func newAnnouncementEnv(t *testing.T) *announcementEnv {
	t.Helper()
	env := testutil.NewEnv()
	e := entity.Event{
		ID: eventID, CircleID: testutil.CircleID,
		Content:   entity.Content{Title: "忘年会", Date: time.Date(2026, 12, 20, 0, 0, 0, 0, time.UTC)},
		CreatedAt: env.Clock.T, UpdatedAt: env.Clock.T,
	}
	if err := env.Events.Save(context.Background(), e); err != nil {
		t.Fatal(err)
	}
	return &announcementEnv{env}
}

var (
	tomorrow  = time.Date(2026, 12, 2, 12, 0, 0, 0, time.UTC)
	nextWeek  = time.Date(2026, 12, 8, 12, 0, 0, 0, time.UTC)
	yesterday = time.Date(2026, 11, 30, 12, 0, 0, 0, time.UTC)
)

func (a *announcementEnv) schedule(who string, at time.Time) (entity.Announcement, error) {
	return event.NewScheduleAnnouncement(a.Events, a.Announcements, a.LineGroups, a.Members, a.Clock, a.IDs).
		Execute(context.Background(), event.ScheduleAnnouncementInput{EventID: eventID, MemberID: who, ScheduledAt: at})
}

func (a *announcementEnv) reschedule(who, id string, at time.Time) error {
	return event.NewRescheduleAnnouncement(a.Events, a.Announcements, a.Members, a.Clock).
		Execute(context.Background(), event.RescheduleAnnouncementInput{AnnouncementID: id, MemberID: who, ScheduledAt: at})
}

func (a *announcementEnv) cancel(who, id string) error {
	return event.NewCancelAnnouncement(a.Events, a.Announcements, a.Members, a.Clock).
		Execute(context.Background(), event.CancelAnnouncementInput{AnnouncementID: id, MemberID: who})
}

func (a *announcementEnv) list(who string) (event.AnnouncementList, error) {
	return event.NewListAnnouncements(a.Events, a.Announcements, a.LineGroups, a.Members).
		Execute(context.Background(), event.ListAnnouncementsInput{EventID: eventID, MemberID: who})
}

// markSent は、予約を、送信済みの状態にする(送信そのものは、別の機能が行う)。
func (a *announcementEnv) markSent(t *testing.T, id string) {
	t.Helper()
	a.Announcements.ForceStatus(id, entity.AnnouncementSent)
}

func TestScheduleAnnouncement(t *testing.T) {
	ctx := context.Background()

	t.Run("正常系", func(t *testing.T) {
		t.Run("管理者は、未来の日時で、送信待ちの予約を登録できる", func(t *testing.T) {
			a := newAnnouncementEnv(t)
			got, err := a.schedule(testutil.Admin, tomorrow)
			if err != nil {
				t.Fatal(err)
			}
			saved, _ := a.Announcements.FindByID(ctx, got.ID)
			if saved.EventID != eventID || !saved.ScheduledAt.Equal(tomorrow) ||
				saved.Status != entity.AnnouncementScheduled || saved.SentAt != nil {
				t.Errorf("予約の内容が違う: %+v", saved)
			}
		})

		t.Run("同じイベントに、複数の予約を登録できる", func(t *testing.T) {
			a := newAnnouncementEnv(t)
			_, _ = a.schedule(testutil.Admin, tomorrow)
			_, err := a.schedule(testutil.Admin, nextWeek)
			l, _ := a.list(testutil.Admin)
			if err != nil || len(l.Items) != 2 {
				t.Errorf("err = %v, 件数 = %d", err, len(l.Items))
			}
		})
	})

	t.Run("異常系", func(t *testing.T) {
		t.Run("過去の日時は予約できない", func(t *testing.T) {
			a := newAnnouncementEnv(t)
			_, err := a.schedule(testutil.Admin, yesterday)
			l, _ := a.list(testutil.Admin)
			if !errors.Is(err, domain.ErrPastSchedule) || len(l.Items) != 0 {
				t.Errorf("err = %v, 件数 = %d", err, len(l.Items))
			}
		})

		t.Run("現在と同じ日時は予約できない", func(t *testing.T) {
			a := newAnnouncementEnv(t)
			if _, err := a.schedule(testutil.Admin, a.Clock.T); !errors.Is(err, domain.ErrPastSchedule) {
				t.Errorf("err = %v", err)
			}
		})

		t.Run("管理者以外は予約できない", func(t *testing.T) {
			a := newAnnouncementEnv(t)
			_, err := a.schedule(testutil.Member1, tomorrow)
			l, _ := a.list(testutil.Admin)
			if !errors.Is(err, domain.ErrNotAdmin) || len(l.Items) != 0 {
				t.Errorf("err = %v, 件数 = %d", err, len(l.Items))
			}
		})

		t.Run("LINE グループが連携されていないサークルでは予約できない", func(t *testing.T) {
			a := newAnnouncementEnv(t)
			a.LineGroups[testutil.CircleID] = false
			if _, err := a.schedule(testutil.Admin, tomorrow); !errors.Is(err, domain.ErrGroupNotLinked) {
				t.Errorf("err = %v", err)
			}
		})

		t.Run("存在しないイベントには予約できない", func(t *testing.T) {
			a := newAnnouncementEnv(t)
			_, err := event.NewScheduleAnnouncement(a.Events, a.Announcements, a.LineGroups, a.Members, a.Clock, a.IDs).
				Execute(ctx, event.ScheduleAnnouncementInput{EventID: "none", MemberID: testutil.Admin, ScheduledAt: tomorrow})
			if !errors.Is(err, domain.ErrNotFound) {
				t.Errorf("err = %v", err)
			}
		})
	})
}

func TestRescheduleAnnouncement(t *testing.T) {
	ctx := context.Background()

	t.Run("正常系", func(t *testing.T) {
		t.Run("管理者は、送信待ちの予約の日時を変えられる", func(t *testing.T) {
			a := newAnnouncementEnv(t)
			s, _ := a.schedule(testutil.Admin, tomorrow)
			if err := a.reschedule(testutil.Admin, s.ID, nextWeek); err != nil {
				t.Fatal(err)
			}
			got, _ := a.Announcements.FindByID(ctx, s.ID)
			if !got.ScheduledAt.Equal(nextWeek) || got.Status != entity.AnnouncementScheduled {
				t.Errorf("予約 = %+v", got)
			}
		})
	})

	t.Run("異常系", func(t *testing.T) {
		t.Run("過去の日時には変えられない", func(t *testing.T) {
			a := newAnnouncementEnv(t)
			s, _ := a.schedule(testutil.Admin, tomorrow)
			err := a.reschedule(testutil.Admin, s.ID, yesterday)
			got, _ := a.Announcements.FindByID(ctx, s.ID)
			if !errors.Is(err, domain.ErrPastSchedule) || !got.ScheduledAt.Equal(tomorrow) {
				t.Errorf("err = %v, 日時 = %v", err, got.ScheduledAt)
			}
		})

		t.Run("管理者以外は変えられない", func(t *testing.T) {
			a := newAnnouncementEnv(t)
			s, _ := a.schedule(testutil.Admin, tomorrow)
			err := a.reschedule(testutil.Member1, s.ID, nextWeek)
			got, _ := a.Announcements.FindByID(ctx, s.ID)
			if !errors.Is(err, domain.ErrNotAdmin) || !got.ScheduledAt.Equal(tomorrow) {
				t.Errorf("err = %v, 日時 = %v", err, got.ScheduledAt)
			}
		})

		t.Run("送信済みの予約は変えられない", func(t *testing.T) {
			a := newAnnouncementEnv(t)
			s, _ := a.schedule(testutil.Admin, tomorrow)
			a.markSent(t, s.ID)
			err := a.reschedule(testutil.Admin, s.ID, nextWeek)
			got, _ := a.Announcements.FindByID(ctx, s.ID)
			if !errors.Is(err, domain.ErrNotScheduled) || !got.ScheduledAt.Equal(tomorrow) {
				t.Errorf("err = %v, 日時 = %v", err, got.ScheduledAt)
			}
		})

		t.Run("取り消した予約は変えられない", func(t *testing.T) {
			a := newAnnouncementEnv(t)
			s, _ := a.schedule(testutil.Admin, tomorrow)
			_ = a.cancel(testutil.Admin, s.ID)
			if err := a.reschedule(testutil.Admin, s.ID, nextWeek); !errors.Is(err, domain.ErrNotScheduled) {
				t.Errorf("err = %v", err)
			}
		})

		t.Run("存在しない予約は変えられない", func(t *testing.T) {
			a := newAnnouncementEnv(t)
			if err := a.reschedule(testutil.Admin, "none", nextWeek); !errors.Is(err, domain.ErrNotFound) {
				t.Errorf("err = %v", err)
			}
		})
	})
}

func TestCancelAnnouncement(t *testing.T) {
	ctx := context.Background()

	t.Run("正常系", func(t *testing.T) {
		t.Run("管理者は、送信待ちの予約を取り消せる(記録は残る)", func(t *testing.T) {
			a := newAnnouncementEnv(t)
			s, _ := a.schedule(testutil.Admin, tomorrow)
			if err := a.cancel(testutil.Admin, s.ID); err != nil {
				t.Fatal(err)
			}
			got, _ := a.Announcements.FindByID(ctx, s.ID)
			if got.Status != entity.AnnouncementCancelled {
				t.Errorf("状態 = %v", got.Status)
			}
		})
	})

	t.Run("異常系", func(t *testing.T) {
		t.Run("管理者以外は取り消せない", func(t *testing.T) {
			a := newAnnouncementEnv(t)
			s, _ := a.schedule(testutil.Admin, tomorrow)
			err := a.cancel(testutil.Member1, s.ID)
			got, _ := a.Announcements.FindByID(ctx, s.ID)
			if !errors.Is(err, domain.ErrNotAdmin) || got.Status != entity.AnnouncementScheduled {
				t.Errorf("err = %v, 状態 = %v", err, got.Status)
			}
		})

		t.Run("送信済みの予約は取り消せない", func(t *testing.T) {
			a := newAnnouncementEnv(t)
			s, _ := a.schedule(testutil.Admin, tomorrow)
			a.markSent(t, s.ID)
			err := a.cancel(testutil.Admin, s.ID)
			got, _ := a.Announcements.FindByID(ctx, s.ID)
			if !errors.Is(err, domain.ErrNotScheduled) || got.Status != entity.AnnouncementSent {
				t.Errorf("err = %v, 状態 = %v", err, got.Status)
			}
		})

		t.Run("取り消し済みの予約は、もう一度取り消せない", func(t *testing.T) {
			a := newAnnouncementEnv(t)
			s, _ := a.schedule(testutil.Admin, tomorrow)
			_ = a.cancel(testutil.Admin, s.ID)
			if err := a.cancel(testutil.Admin, s.ID); !errors.Is(err, domain.ErrNotScheduled) {
				t.Errorf("err = %v", err)
			}
		})
	})
}

func TestListAnnouncements(t *testing.T) {
	t.Run("正常系", func(t *testing.T) {
		t.Run("管理者は、送信予定日時の早い順に、取り消し済みも含めて見られる", func(t *testing.T) {
			a := newAnnouncementEnv(t)
			late, _ := a.schedule(testutil.Admin, nextWeek)
			early, _ := a.schedule(testutil.Admin, tomorrow)
			_ = a.cancel(testutil.Admin, late.ID)
			l, err := a.list(testutil.Admin)
			if err != nil || len(l.Items) != 2 || l.Items[0].ID != early.ID || l.Items[1].Status != entity.AnnouncementCancelled {
				t.Errorf("err = %v, 一覧 = %+v", err, l.Items)
			}
		})

		t.Run("LINE グループの連携状況も返す", func(t *testing.T) {
			a := newAnnouncementEnv(t)
			l1, _ := a.list(testutil.Admin)
			a.LineGroups[testutil.CircleID] = false
			l2, _ := a.list(testutil.Admin)
			if !l1.GroupLinked || l2.GroupLinked {
				t.Errorf("連携済み = %v → %v", l1.GroupLinked, l2.GroupLinked)
			}
		})
	})

	t.Run("異常系", func(t *testing.T) {
		t.Run("管理者以外は見られない", func(t *testing.T) {
			a := newAnnouncementEnv(t)
			if _, err := a.list(testutil.Member1); !errors.Is(err, domain.ErrNotAdmin) {
				t.Errorf("err = %v", err)
			}
		})
	})
}
