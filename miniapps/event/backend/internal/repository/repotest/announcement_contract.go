package repotest

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/enoro/eiger-webapp/miniapps/event/backend/internal/domain"
	"github.com/enoro/eiger-webapp/miniapps/event/backend/internal/domain/entity"
	"github.com/enoro/eiger-webapp/miniapps/event/backend/internal/domain/repository"
)

// RunAnnouncementRepositoryContract は AnnouncementRepository の契約テスト。
// newRepo は、空の repository と、イベントを用意する関数(postgres は、イベントの行が要るため)を返すこと。
// force は、送信済みなど、状態を直接変えるための関数(送信そのものは別の機能が行う)。
func RunAnnouncementRepositoryContract(t *testing.T, newRepo func(t *testing.T) (repo repository.AnnouncementRepository, seedEvent func(id string), force func(id string, s entity.AnnouncementStatus))) {
	ctx := context.Background()
	base := time.Date(2026, 12, 1, 9, 0, 0, 0, time.UTC)
	ann := func(id, eventID string, at time.Time) entity.Announcement {
		return entity.Announcement{ID: id, EventID: eventID, ScheduledAt: at, Status: entity.AnnouncementScheduled, CreatedAt: base, UpdatedAt: base}
	}
	setup := func(t *testing.T, events ...string) (repository.AnnouncementRepository, func(string, entity.AnnouncementStatus)) {
		repo, seed, force := newRepo(t)
		for _, e := range events {
			seed(e)
		}
		return repo, force
	}

	t.Run("保存した予約を、ID で取得できる", func(t *testing.T) {
		repo, _ := setup(t, "e1")
		a := ann("a1", "e1", base.Add(24*time.Hour))
		if err := repo.Create(ctx, a); err != nil {
			t.Fatal(err)
		}
		got, err := repo.FindByID(ctx, "a1")
		if err != nil || got.EventID != "e1" || !got.ScheduledAt.Equal(a.ScheduledAt) || got.Status != entity.AnnouncementScheduled || got.SentAt != nil {
			t.Errorf("got = %+v, err = %v", got, err)
		}
	})

	t.Run("存在しない予約は、見つからない", func(t *testing.T) {
		repo, _ := setup(t)
		if _, err := repo.FindByID(ctx, "none"); !errors.Is(err, domain.ErrNotFound) {
			t.Errorf("err = %v", err)
		}
	})

	t.Run("イベントの予約を、送信予定日時の早い順に一覧できる(他のイベントは含まない)", func(t *testing.T) {
		repo, _ := setup(t, "e1", "e2")
		_ = repo.Create(ctx, ann("a-late", "e1", base.Add(48*time.Hour)))
		_ = repo.Create(ctx, ann("a-early", "e1", base.Add(24*time.Hour)))
		_ = repo.Create(ctx, ann("a-other", "e2", base.Add(time.Hour)))
		got, err := repo.ListByEvent(ctx, "e1")
		if err != nil || len(got) != 2 || got[0].ID != "a-early" || got[1].ID != "a-late" {
			t.Errorf("got = %+v, err = %v", got, err)
		}
	})

	t.Run("送信待ちの予約は、日時を変えられる", func(t *testing.T) {
		repo, _ := setup(t, "e1")
		_ = repo.Create(ctx, ann("a1", "e1", base.Add(24*time.Hour)))
		later := base.Add(72 * time.Hour)
		now := base.Add(time.Minute)
		if err := repo.Reschedule(ctx, "a1", later, now); err != nil {
			t.Fatal(err)
		}
		got, _ := repo.FindByID(ctx, "a1")
		if !got.ScheduledAt.Equal(later) || !got.UpdatedAt.Equal(now) || got.Status != entity.AnnouncementScheduled {
			t.Errorf("got = %+v", got)
		}
	})

	t.Run("送信待ちの予約は、取り消せる", func(t *testing.T) {
		repo, _ := setup(t, "e1")
		_ = repo.Create(ctx, ann("a1", "e1", base.Add(24*time.Hour)))
		if err := repo.Cancel(ctx, "a1", base.Add(time.Minute)); err != nil {
			t.Fatal(err)
		}
		got, _ := repo.FindByID(ctx, "a1")
		if got.Status != entity.AnnouncementCancelled {
			t.Errorf("状態 = %v", got.Status)
		}
	})

	for _, st := range []entity.AnnouncementStatus{entity.AnnouncementSent, entity.AnnouncementCancelled} {
		st := st
		t.Run("状態が "+string(st)+" の予約は、日時を変えても取り消しても、何も変わらない", func(t *testing.T) {
			repo, force := setup(t, "e1")
			at := base.Add(24 * time.Hour)
			_ = repo.Create(ctx, ann("a1", "e1", at))
			force("a1", st)
			e1 := repo.Reschedule(ctx, "a1", base.Add(72*time.Hour), base.Add(time.Minute))
			e2 := repo.Cancel(ctx, "a1", base.Add(time.Minute))
			got, _ := repo.FindByID(ctx, "a1")
			if !errors.Is(e1, domain.ErrNotScheduled) || !errors.Is(e2, domain.ErrNotScheduled) || got.Status != st || !got.ScheduledAt.Equal(at) {
				t.Errorf("e1 = %v, e2 = %v, got = %+v", e1, e2, got)
			}
		})
	}

	t.Run("存在しない予約は、変更も取り消しもできない", func(t *testing.T) {
		repo, _ := setup(t)
		e1 := repo.Reschedule(ctx, "none", base, base)
		e2 := repo.Cancel(ctx, "none", base)
		if !errors.Is(e1, domain.ErrNotFound) || !errors.Is(e2, domain.ErrNotFound) {
			t.Errorf("e1 = %v, e2 = %v", e1, e2)
		}
	})
}
