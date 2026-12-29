package repotest

import (
	"context"
	"errors"
	"sync"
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

// RunAnnouncementDeliveryContract は、送信(スケジューラ)のための、確保・記録の契約テスト。
func RunAnnouncementDeliveryContract(t *testing.T, newRepo func(t *testing.T) (repo repository.AnnouncementRepository, seedEvent func(id string), force func(id string, s entity.AnnouncementStatus))) {
	ctx := context.Background()
	base := time.Date(2026, 12, 1, 9, 0, 0, 0, time.UTC)
	const retry = 5 * time.Minute
	const maxAttempts = 3
	setup := func(t *testing.T, ids ...string) repository.AnnouncementRepository {
		repo, seed, _ := newRepo(t)
		seed("e1")
		for i, id := range ids {
			err := repo.Create(ctx, entity.Announcement{ID: id, EventID: "e1", ScheduledAt: base.Add(time.Duration(i) * time.Minute), Status: entity.AnnouncementScheduled, CreatedAt: base, UpdatedAt: base})
			if err != nil {
				t.Fatal(err)
			}
		}
		return repo
	}
	claim := func(repo repository.AnnouncementRepository, now time.Time) []entity.Announcement {
		got, err := repo.ClaimDue(ctx, now, retry, maxAttempts, 10)
		if err != nil {
			t.Fatal(err)
		}
		return got
	}

	t.Run("送信予定日時を過ぎた予約だけを、早い順に確保し、試行回数が 1 になる", func(t *testing.T) {
		repo := setup(t, "a1", "a2", "a3")
		got := claim(repo, base.Add(time.Minute)) // a3 は base+2 分なのでまだ
		if len(got) != 2 || got[0].ID != "a1" || got[1].ID != "a2" || got[0].Attempts != 1 {
			t.Errorf("got = %+v", got)
		}
	})

	t.Run("確保した予約は、続けて確保しても、二度は返らない", func(t *testing.T) {
		repo := setup(t, "a1")
		first := claim(repo, base)
		second := claim(repo, base.Add(time.Second))
		if len(first) != 1 || len(second) != 0 {
			t.Errorf("first = %d, second = %d", len(first), len(second))
		}
	})

	t.Run("同時に確保しようとしても、1 つの実行だけが確保できる", func(t *testing.T) {
		repo := setup(t, "a1")
		var wg sync.WaitGroup
		var mu sync.Mutex
		total := 0
		for i := 0; i < 8; i++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				got, err := repo.ClaimDue(ctx, base, retry, maxAttempts, 10)
				if err != nil {
					t.Error(err)
					return
				}
				mu.Lock()
				total += len(got)
				mu.Unlock()
			}()
		}
		wg.Wait()
		if total != 1 {
			t.Errorf("確保できた件数の合計 = %d", total)
		}
	})

	t.Run("確保した実行が落ちても、再試行の間隔が過ぎれば、別の実行が確保し直せる", func(t *testing.T) {
		repo := setup(t, "a1")
		claim(repo, base)
		before := claim(repo, base.Add(retry-time.Second))
		after := claim(repo, base.Add(retry))
		if len(before) != 0 || len(after) != 1 || after[0].Attempts != 2 {
			t.Errorf("before = %d, after = %+v", len(before), after)
		}
	})

	t.Run("試行回数の上限に達した予約は、確保されない", func(t *testing.T) {
		repo := setup(t, "a1")
		now := base
		for i := 0; i < maxAttempts; i++ {
			if got := claim(repo, now); len(got) != 1 {
				t.Fatalf("%d 回目: %d 件", i+1, len(got))
			}
			now = now.Add(retry)
		}
		if got := claim(repo, now); len(got) != 0 {
			t.Errorf("上限のあとに確保された: %+v", got)
		}
	})

	t.Run("確保できる件数は、limit までで、残りは次に確保される", func(t *testing.T) {
		repo := setup(t, "a1", "a2", "a3")
		first, _ := repo.ClaimDue(ctx, base.Add(time.Hour), retry, maxAttempts, 2)
		second, _ := repo.ClaimDue(ctx, base.Add(time.Hour), retry, maxAttempts, 2)
		if len(first) != 2 || len(second) != 1 || second[0].ID != "a3" {
			t.Errorf("first = %d, second = %+v", len(first), second)
		}
	})

	t.Run("取り消した予約は、確保されない", func(t *testing.T) {
		repo := setup(t, "a1")
		_ = repo.Cancel(ctx, "a1", base)
		if got := claim(repo, base.Add(time.Hour)); len(got) != 0 {
			t.Errorf("got = %+v", got)
		}
	})

	t.Run("送信済みにすると、送信日時が付き、確保されなくなる。もう一度は送信済みにできない", func(t *testing.T) {
		repo := setup(t, "a1")
		claim(repo, base)
		if err := repo.MarkSent(ctx, "a1", base.Add(time.Second)); err != nil {
			t.Fatal(err)
		}
		got, _ := repo.FindByID(ctx, "a1")
		again := repo.MarkSent(ctx, "a1", base.Add(2*time.Second))
		if got.Status != entity.AnnouncementSent || got.SentAt == nil || !got.SentAt.Equal(base.Add(time.Second)) || !errors.Is(again, domain.ErrNotScheduled) {
			t.Errorf("got = %+v, again = %v", got, again)
		}
		if c := claim(repo, base.Add(time.Hour)); len(c) != 0 {
			t.Errorf("確保された: %+v", c)
		}
	})

	t.Run("失敗を記録しても送信待ちのまま残り、あきらめると送信失敗になる", func(t *testing.T) {
		repo := setup(t, "a1")
		claim(repo, base)
		_ = repo.RecordFailure(ctx, "a1", "boom", false, base)
		got, _ := repo.FindByID(ctx, "a1")
		if got.Status != entity.AnnouncementScheduled || got.LastError != "boom" || got.Attempts != 1 {
			t.Fatalf("got = %+v", got)
		}
		_ = repo.RecordFailure(ctx, "a1", "boom2", true, base)
		got, _ = repo.FindByID(ctx, "a1")
		if got.Status != entity.AnnouncementFailed || got.LastError != "boom2" {
			t.Errorf("got = %+v", got)
		}
	})

	t.Run("日時を変えると、試行回数・失敗の理由・再試行の待ちが戻り、新しい日時から確保される", func(t *testing.T) {
		repo := setup(t, "a1")
		claim(repo, base)
		_ = repo.RecordFailure(ctx, "a1", "boom", false, base)
		if err := repo.Reschedule(ctx, "a1", base.Add(time.Minute), base); err != nil {
			t.Fatal(err)
		}
		got, _ := repo.FindByID(ctx, "a1")
		c := claim(repo, base.Add(time.Minute))
		if got.Attempts != 0 || got.LastError != "" || len(c) != 1 {
			t.Errorf("got = %+v, claimed = %d", got, len(c))
		}
	})
}
