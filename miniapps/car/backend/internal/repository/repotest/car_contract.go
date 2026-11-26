package repotest

import (
	"context"
	"errors"
	"testing"

	"github.com/enoro/eiger-webapp/miniapps/car/backend/internal/domain"
	"github.com/enoro/eiger-webapp/miniapps/car/backend/internal/domain/entity"
	"github.com/enoro/eiger-webapp/miniapps/car/backend/internal/domain/repository"
)

// RunCarRepositoryContract は CarRepository の契約テスト。
// newRepo は、呼ばれるたびに、空の repository を返すこと。
func RunCarRepositoryContract(t *testing.T, newRepo func(t *testing.T) repository.CarRepository) {
	ctx := context.Background()
	car := func(id, circleID string) entity.Car {
		return entity.Car{ID: id, CircleID: circleID, Name: "車 " + id, PlateNumber: "品川 300 あ " + id, Available: true}
	}

	t.Run("保存した車を ID で取得できる", func(t *testing.T) {
		repo := newRepo(t)
		if err := repo.Save(ctx, car("c1", "circle-1")); err != nil {
			t.Fatal(err)
		}
		got, err := repo.FindByID(ctx, "c1")
		if err != nil {
			t.Fatal(err)
		}
		if got != car("c1", "circle-1") {
			t.Errorf("保存した内容と一致しない: %+v", got)
		}
	})

	t.Run("存在しない ID は ErrNotFound になる", func(t *testing.T) {
		if _, err := newRepo(t).FindByID(ctx, "none"); !errors.Is(err, domain.ErrNotFound) {
			t.Errorf("ErrNotFound を期待: %v", err)
		}
	})

	t.Run("同じ ID で保存し直すと、内容が更新される", func(t *testing.T) {
		repo := newRepo(t)
		c := car("c1", "circle-1")
		_ = repo.Save(ctx, c)
		c.Available = false
		c.Name = "名前を変更"
		if err := repo.Save(ctx, c); err != nil {
			t.Fatal(err)
		}
		got, _ := repo.FindByID(ctx, "c1")
		if got.Available || got.Name != "名前を変更" {
			t.Errorf("更新が反映されていない: %+v", got)
		}
	})

	t.Run("サークルの車だけを、ID 順に一覧できる", func(t *testing.T) {
		repo := newRepo(t)
		for _, c := range []entity.Car{car("c2", "circle-1"), car("c1", "circle-1"), car("c3", "circle-2")} {
			if err := repo.Save(ctx, c); err != nil {
				t.Fatal(err)
			}
		}
		got, err := repo.ListByCircle(ctx, "circle-1")
		if err != nil {
			t.Fatal(err)
		}
		if len(got) != 2 || got[0].ID != "c1" || got[1].ID != "c2" {
			t.Errorf("c1, c2 の順のはず: %+v", got)
		}
	})

	t.Run("車がないサークルは、空の一覧になる", func(t *testing.T) {
		got, err := newRepo(t).ListByCircle(ctx, "circle-1")
		if err != nil || len(got) != 0 {
			t.Errorf("空の一覧のはず: %+v, %v", got, err)
		}
	})
}
