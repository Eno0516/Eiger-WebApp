package repotest

import (
	"context"
	"errors"
	"reflect"
	"testing"
	"time"

	"github.com/enoro/eiger-webapp/miniapps/event/backend/internal/domain"
	"github.com/enoro/eiger-webapp/miniapps/event/backend/internal/domain/entity"
	"github.com/enoro/eiger-webapp/miniapps/event/backend/internal/domain/repository"
)

// RunParticipationRepositoryContract は ParticipationRepository の契約テスト。
// newRepo は、空の repository と、イベントを用意する関数を返すこと
// (DB の実装は、存在するイベントにしか申込を入れられないため)。
func RunParticipationRepositoryContract(t *testing.T, newRepo func(t *testing.T) (repository.ParticipationRepository, func(eventID string))) {
	ctx := context.Background()
	t0 := time.Date(2026, 12, 1, 9, 0, 0, 0, time.UTC)
	apply := func(eventID, userID string, at time.Time) entity.Participation {
		return entity.Participation{
			EventID: eventID, UserID: userID, Status: entity.StatusApplied,
			Answers:   map[string][]string{"q1": {"あり"}, "q2": {"肉", "魚"}},
			CreatedAt: at, UpdatedAt: at,
		}
	}

	t.Run("申し込んだ内容を、回答・状態・日時そのままで取得できる", func(t *testing.T) {
		repo, seed := newRepo(t)
		seed("e1")
		want := apply("e1", "u1", t0)
		if err := repo.Create(ctx, want); err != nil {
			t.Fatal(err)
		}
		got, err := repo.Find(ctx, "e1", "u1")
		if err != nil || got.Status != want.Status || !reflect.DeepEqual(got.Answers, want.Answers) ||
			!got.CreatedAt.Equal(t0) || !got.UpdatedAt.Equal(t0) {
			t.Errorf("申し込んだ内容と一致しない: %+v, %v", got, err)
		}
	})

	t.Run("回答が空でも申し込める", func(t *testing.T) {
		repo, seed := newRepo(t)
		seed("e1")
		p := apply("e1", "u1", t0)
		p.Answers = nil
		if err := repo.Create(ctx, p); err != nil {
			t.Fatal(err)
		}
		got, err := repo.Find(ctx, "e1", "u1")
		if err != nil || len(got.Answers) != 0 {
			t.Errorf("回答は空のはず: %+v, %v", got, err)
		}
	})

	t.Run("同じ人が同じイベントに、2 回は申し込めない", func(t *testing.T) {
		repo, seed := newRepo(t)
		seed("e1")
		_ = repo.Create(ctx, apply("e1", "u1", t0))
		if err := repo.Create(ctx, apply("e1", "u1", t0)); !errors.Is(err, domain.ErrAlreadyApplied) {
			t.Errorf("ErrAlreadyApplied のはず: %v", err)
		}
	})

	t.Run("申し込んでいない人を探すと、見つからない", func(t *testing.T) {
		repo, seed := newRepo(t)
		seed("e1")
		if _, err := repo.Find(ctx, "e1", "u1"); !errors.Is(err, domain.ErrNotFound) {
			t.Errorf("ErrNotFound のはず: %v", err)
		}
	})

	t.Run("回答だけを置き換え、状態と申込日時は変わらない", func(t *testing.T) {
		repo, seed := newRepo(t)
		seed("e1")
		p := apply("e1", "u1", t0)
		p.Status = entity.StatusConfirmed
		_ = repo.Create(ctx, p)
		later := t0.Add(time.Hour)
		next := map[string][]string{"q1": {"なし"}}
		if err := repo.UpdateAnswers(ctx, "e1", "u1", next, later); err != nil {
			t.Fatal(err)
		}
		got, _ := repo.Find(ctx, "e1", "u1")
		if !reflect.DeepEqual(got.Answers, next) || got.Status != entity.StatusConfirmed ||
			!got.CreatedAt.Equal(t0) || !got.UpdatedAt.Equal(later) {
			t.Errorf("回答だけが変わるはず: %+v", got)
		}
	})

	t.Run("申し込んでいない人の回答は、置き換えられない", func(t *testing.T) {
		repo, seed := newRepo(t)
		seed("e1")
		if err := repo.UpdateAnswers(ctx, "e1", "u1", nil, t0); !errors.Is(err, domain.ErrNotFound) {
			t.Errorf("ErrNotFound のはず: %v", err)
		}
	})

	t.Run("取り消すと、申込がなくなり、もう一度申し込める", func(t *testing.T) {
		repo, seed := newRepo(t)
		seed("e1")
		_ = repo.Create(ctx, apply("e1", "u1", t0))
		if err := repo.Delete(ctx, "e1", "u1"); err != nil {
			t.Fatal(err)
		}
		if _, err := repo.Find(ctx, "e1", "u1"); !errors.Is(err, domain.ErrNotFound) {
			t.Errorf("なくなっているはず: %v", err)
		}
		if err := repo.Create(ctx, apply("e1", "u1", t0)); err != nil {
			t.Errorf("もう一度申し込めるはず: %v", err)
		}
	})

	t.Run("申込がない人を取り消しても、エラーにならない", func(t *testing.T) {
		repo, seed := newRepo(t)
		seed("e1")
		if err := repo.Delete(ctx, "e1", "u1"); err != nil {
			t.Error(err)
		}
	})

	t.Run("イベントの申込を、申し込んだ順(同時刻なら userID 順)で取得できる", func(t *testing.T) {
		repo, seed := newRepo(t)
		seed("e1")
		seed("e2")
		_ = repo.Create(ctx, apply("e1", "u3", t0.Add(time.Minute)))
		_ = repo.Create(ctx, apply("e1", "u2", t0))
		_ = repo.Create(ctx, apply("e1", "u1", t0))
		_ = repo.Create(ctx, apply("e2", "u9", t0))
		got, err := repo.ListByEvent(ctx, "e1")
		if err != nil || len(got) != 3 || got[0].UserID != "u1" || got[1].UserID != "u2" || got[2].UserID != "u3" {
			t.Errorf("u1, u2, u3 の順のはず: %+v, %v", got, err)
		}
	})

	t.Run("申込がないイベントの一覧は、空になる", func(t *testing.T) {
		repo, seed := newRepo(t)
		seed("e1")
		got, err := repo.ListByEvent(ctx, "e1")
		if err != nil || len(got) != 0 {
			t.Errorf("空のはず: %+v, %v", got, err)
		}
	})

	t.Run("イベントに申込があるかを、イベントごとに答える", func(t *testing.T) {
		repo, seed := newRepo(t)
		seed("e1")
		seed("e2")
		_ = repo.Create(ctx, apply("e1", "u1", t0))
		has1, _ := repo.HasApplications(ctx, "e1")
		has2, _ := repo.HasApplications(ctx, "e2")
		if !has1 || has2 {
			t.Errorf("e1 だけ true のはず: %v, %v", has1, has2)
		}
	})

	t.Run("複数人の状態を一度に変え、回答と申込日時は変わらない", func(t *testing.T) {
		repo, seed := newRepo(t)
		seed("e1")
		_ = repo.Create(ctx, apply("e1", "u1", t0))
		_ = repo.Create(ctx, apply("e1", "u2", t0))
		_ = repo.Create(ctx, apply("e1", "u3", t0))
		later := t0.Add(time.Hour)
		if err := repo.UpdateStatuses(ctx, "e1", []string{"u1", "u2"}, entity.StatusConfirmed, later); err != nil {
			t.Fatal(err)
		}
		u1, _ := repo.Find(ctx, "e1", "u1")
		u3, _ := repo.Find(ctx, "e1", "u3")
		if u1.Status != entity.StatusConfirmed || !u1.UpdatedAt.Equal(later) || !u1.CreatedAt.Equal(t0) ||
			!reflect.DeepEqual(u1.Answers, apply("e1", "u1", t0).Answers) {
			t.Errorf("u1 の状態だけが変わるはず: %+v", u1)
		}
		if u3.Status != entity.StatusApplied || !u3.UpdatedAt.Equal(t0) {
			t.Errorf("u3 は変わらないはず: %+v", u3)
		}
	})

	t.Run("状態の変更は、別のイベントの同じ人に影響しない", func(t *testing.T) {
		repo, seed := newRepo(t)
		seed("e1")
		seed("e2")
		_ = repo.Create(ctx, apply("e1", "u1", t0))
		_ = repo.Create(ctx, apply("e2", "u1", t0))
		_ = repo.UpdateStatuses(ctx, "e1", []string{"u1"}, entity.StatusRejected, t0)
		other, _ := repo.Find(ctx, "e2", "u1")
		if other.Status != entity.StatusApplied {
			t.Errorf("e2 は変わらないはず: %+v", other)
		}
	})

	t.Run("対象に申し込んでいない人が 1 人でもいれば、ErrNotFound で、誰も変えない", func(t *testing.T) {
		repo, seed := newRepo(t)
		seed("e1")
		_ = repo.Create(ctx, apply("e1", "u1", t0))
		err := repo.UpdateStatuses(ctx, "e1", []string{"u1", "nobody"}, entity.StatusConfirmed, t0.Add(time.Hour))
		if !errors.Is(err, domain.ErrNotFound) {
			t.Errorf("ErrNotFound のはず: %v", err)
		}
		got, _ := repo.Find(ctx, "e1", "u1")
		if got.Status != entity.StatusApplied {
			t.Errorf("u1 も変わってはいけない: %+v", got)
		}
	})
}
