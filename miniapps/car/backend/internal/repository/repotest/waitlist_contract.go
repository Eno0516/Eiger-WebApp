package repotest

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/enoro/eiger-webapp/miniapps/car/backend/internal/domain"
	"github.com/enoro/eiger-webapp/miniapps/car/backend/internal/domain/entity"
	"github.com/enoro/eiger-webapp/miniapps/car/backend/internal/domain/repository"
)

// RunWaitlistRepositoryContract は WaitlistRepository の契約テスト。
// newRepo は、呼ばれるたびに、空の repository を返すこと。
func RunWaitlistRepositoryContract(t *testing.T, newRepo func(t *testing.T) repository.WaitlistRepository) {
	ctx := context.Background()
	entry := func(t *testing.T, id, carID string, startH, endH, createdH int) entity.WaitlistEntry {
		t.Helper()
		return entity.WaitlistEntry{
			ID: id, CarID: carID, CircleID: "circle-1", MemberID: "m1", Status: entity.WaitlistWaiting,
			Period: rng(t, startH, endH), CreatedAt: base.Add(time.Duration(createdH) * time.Hour),
		}
	}
	mustSave := func(t *testing.T, repo repository.WaitlistRepository, w entity.WaitlistEntry) {
		t.Helper()
		if err := repo.Save(ctx, w); err != nil {
			t.Fatal(err)
		}
	}

	t.Run("保存したキャンセル待ちを、車と期間で取得できる", func(t *testing.T) {
		repo := newRepo(t)
		want := entry(t, "w1", "car-1", 10, 12, 1)
		mustSave(t, repo, want)
		got, err := repo.ListByCarInRange(ctx, "car-1", rng(t, 9, 13))
		if err != nil {
			t.Fatal(err)
		}
		if len(got) != 1 {
			t.Fatalf("1 件のはず: %+v", got)
		}
		g := got[0]
		if g.ID != "w1" || g.CircleID != "circle-1" || g.MemberID != "m1" || g.Status != entity.WaitlistWaiting ||
			!g.Period.Start().Equal(want.Period.Start()) || !g.Period.End().Equal(want.Period.End()) || !g.CreatedAt.Equal(want.CreatedAt) {
			t.Errorf("保存した内容と一致しない: %+v", g)
		}
	})

	t.Run("期間と重なり、同じ車のものだけを、申請の早い順に返す(接しているだけは含まない)", func(t *testing.T) {
		repo := newRepo(t)
		mustSave(t, repo, entry(t, "late", "car-1", 10, 12, 3))
		mustSave(t, repo, entry(t, "early", "car-1", 11, 13, 1))
		mustSave(t, repo, entry(t, "touch", "car-1", 12, 14, 2))
		mustSave(t, repo, entry(t, "other-car", "car-2", 10, 12, 1))
		got, err := repo.ListByCarInRange(ctx, "car-1", rng(t, 9, 12))
		if err != nil {
			t.Fatal(err)
		}
		gotIDs := make([]string, 0, len(got))
		for _, w := range got {
			gotIDs = append(gotIDs, w.ID)
		}
		if !equal(gotIDs, []string{"early", "late"}) {
			t.Errorf("early, late の順のはず: %v", gotIDs)
		}
	})

	t.Run("保存したキャンセル待ちを ID で取得できる", func(t *testing.T) {
		repo := newRepo(t)
		mustSave(t, repo, entry(t, "w1", "car-1", 10, 12, 1))
		got, err := repo.FindByID(ctx, "w1")
		if err != nil {
			t.Fatal(err)
		}
		if got.ID != "w1" || got.CarID != "car-1" || got.Status != entity.WaitlistWaiting {
			t.Errorf("保存した内容と一致しない: %+v", got)
		}
	})

	t.Run("存在しない ID は ErrNotFound になる", func(t *testing.T) {
		if _, err := newRepo(t).FindByID(ctx, "none"); !errors.Is(err, domain.ErrNotFound) {
			t.Errorf("ErrNotFound を期待: %v", err)
		}
	})

	t.Run("同じ ID で保存すると、状態が更新される", func(t *testing.T) {
		repo := newRepo(t)
		w := entry(t, "w1", "car-1", 10, 12, 1)
		mustSave(t, repo, w)
		w.Status = entity.WaitlistWithdrawn
		mustSave(t, repo, w)
		got, err := repo.FindByID(ctx, "w1")
		if err != nil {
			t.Fatal(err)
		}
		if got.Status != entity.WaitlistWithdrawn {
			t.Errorf("状態は withdrawn に更新されているはず: %v", got.Status)
		}
	})

	t.Run("メンバーのキャンセル待ちを、サークルで絞り、希望の開始の早い順に取得できる", func(t *testing.T) {
		repo := newRepo(t)
		late := entry(t, "late", "car-1", 14, 16, 1)
		early := entry(t, "early", "car-2", 9, 11, 2)
		other := entry(t, "other-member", "car-1", 10, 12, 1)
		other.MemberID = "m2"
		otherCircle := entry(t, "other-circle", "car-3", 10, 12, 1)
		otherCircle.CircleID = "circle-2"
		for _, w := range []entity.WaitlistEntry{late, early, other, otherCircle} {
			mustSave(t, repo, w)
		}
		got, err := repo.ListByMember(ctx, "circle-1", "m1")
		if err != nil {
			t.Fatal(err)
		}
		gotIDs := make([]string, 0, len(got))
		for _, w := range got {
			gotIDs = append(gotIDs, w.ID)
		}
		if !equal(gotIDs, []string{"early", "late"}) {
			t.Errorf("early, late の順のはず: %v", gotIDs)
		}
	})
}
