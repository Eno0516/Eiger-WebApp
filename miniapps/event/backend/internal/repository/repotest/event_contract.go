// Package repotest は、repository 実装(memory / postgres)が共通で満たすべき契約テスト。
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

func sameEvent(a, b entity.Event) bool {
	if a.ID != b.ID || a.CircleID != b.CircleID || a.Title != b.Title || a.Description != b.Description ||
		a.ParticipantNotes != b.ParticipantNotes || !a.Date.Equal(b.Date) ||
		!a.CreatedAt.Equal(b.CreatedAt) || !a.UpdatedAt.Equal(b.UpdatedAt) {
		return false
	}
	if (a.LineGroupURL == nil) != (b.LineGroupURL == nil) {
		return false
	}
	return a.LineGroupURL == nil || *a.LineGroupURL == *b.LineGroupURL
}

// RunEventRepositoryContract は EventRepository の契約テスト。
// newRepo は、呼ばれるたびに、空の repository を返すこと。
func RunEventRepositoryContract(t *testing.T, newRepo func(t *testing.T) repository.EventRepository) {
	ctx := context.Background()
	created := time.Date(2026, 12, 1, 9, 0, 0, 0, time.UTC)
	event := func(id, circleID string, day int) entity.Event {
		return entity.Event{
			ID: id, CircleID: circleID,
			Content: entity.Content{
				Title: "イベント " + id, Date: time.Date(2026, 12, day, 0, 0, 0, 0, time.UTC),
				Description: "告知 " + id, ParticipantNotes: "案内 " + id,
			},
			CreatedAt: created, UpdatedAt: created,
		}
	}

	t.Run("保存したイベントを、すべての項目そのままで一覧できる", func(t *testing.T) {
		repo := newRepo(t)
		url := "https://line.me/ti/g/abc"
		e := event("e1", "circle-1", 24)
		e.LineGroupURL = &url
		if err := repo.Save(ctx, e); err != nil {
			t.Fatal(err)
		}
		got, err := repo.ListByCircle(ctx, "circle-1")
		if err != nil || len(got) != 1 || !sameEvent(got[0], e) {
			t.Errorf("保存した内容と一致しない: %+v, %v", got, err)
		}
	})

	t.Run("保存したイベントを、ID で取得できる", func(t *testing.T) {
		repo := newRepo(t)
		url := "https://line.me/ti/g/abc"
		e := event("e1", "circle-1", 24)
		e.LineGroupURL = &url
		_ = repo.Save(ctx, e)
		_ = repo.Save(ctx, event("e2", "circle-1", 25))
		got, err := repo.FindByID(ctx, "e1")
		if err != nil || !sameEvent(got, e) {
			t.Errorf("保存した内容と一致しない: %+v, %v", got, err)
		}
	})

	t.Run("存在しない ID は ErrNotFound になる", func(t *testing.T) {
		if _, err := newRepo(t).FindByID(ctx, "none"); !errors.Is(err, domain.ErrNotFound) {
			t.Errorf("ErrNotFound を期待: %v", err)
		}
	})

	t.Run("LINE グループの URL が未設定のイベントは、未設定のまま戻る", func(t *testing.T) {
		repo := newRepo(t)
		if err := repo.Save(ctx, event("e1", "circle-1", 24)); err != nil {
			t.Fatal(err)
		}
		got, _ := repo.ListByCircle(ctx, "circle-1")
		if len(got) != 1 || got[0].LineGroupURL != nil {
			t.Errorf("nil のはず: %+v", got)
		}
	})

	t.Run("サークルのイベントだけを、日付の新しい順(同じ日付なら ID 順)で一覧する", func(t *testing.T) {
		repo := newRepo(t)
		for _, e := range []entity.Event{
			event("e1", "circle-1", 10), event("e3", "circle-1", 20), event("e2", "circle-1", 20), event("e9", "circle-2", 30),
		} {
			if err := repo.Save(ctx, e); err != nil {
				t.Fatal(err)
			}
		}
		got, err := repo.ListByCircle(ctx, "circle-1")
		if err != nil || len(got) != 3 || got[0].ID != "e2" || got[1].ID != "e3" || got[2].ID != "e1" {
			t.Errorf("e2, e3, e1 の順のはず: %+v, %v", got, err)
		}
	})

	t.Run("イベントがないサークルは、空の一覧になる", func(t *testing.T) {
		got, err := newRepo(t).ListByCircle(ctx, "circle-1")
		if err != nil || len(got) != 0 {
			t.Errorf("空の一覧のはず: %+v, %v", got, err)
		}
	})

	t.Run("同じ ID で保存し直すと中身が更新され、サークルと作成日時は変わらない", func(t *testing.T) {
		repo := newRepo(t)
		e := event("e1", "circle-1", 24)
		_ = repo.Save(ctx, e)
		changed := event("e1", "circle-2", 25)
		changed.Title = "名前を変更"
		changed.CreatedAt = created.Add(time.Hour)
		changed.UpdatedAt = created.Add(2 * time.Hour)
		if err := repo.Save(ctx, changed); err != nil {
			t.Fatal(err)
		}
		got, _ := repo.ListByCircle(ctx, "circle-1")
		if len(got) != 1 || got[0].Title != "名前を変更" || !got[0].CreatedAt.Equal(created) || !got[0].UpdatedAt.Equal(created.Add(2*time.Hour)) {
			t.Errorf("更新が反映され、作成日時は元のままのはず: %+v", got)
		}
		if other, _ := repo.ListByCircle(ctx, "circle-2"); len(other) != 0 {
			t.Errorf("サークルは変わらないはず: %+v", other)
		}
	})

	t.Run("確定すると、確定日時が付く", func(t *testing.T) {
		repo := newRepo(t)
		_ = repo.Save(ctx, event("e1", "c1", 24))
		at := created.Add(time.Hour)
		if err := repo.Confirm(ctx, "e1", at); err != nil {
			t.Fatal(err)
		}
		got, _ := repo.FindByID(ctx, "e1")
		if got.ConfirmedAt == nil || !got.ConfirmedAt.Equal(at) {
			t.Errorf("確定日時が付くはず: %v", got.ConfirmedAt)
		}
	})

	t.Run("確定していないイベントの確定日時は、未設定のまま", func(t *testing.T) {
		repo := newRepo(t)
		_ = repo.Save(ctx, event("e1", "c1", 24))
		got, _ := repo.FindByID(ctx, "e1")
		if got.ConfirmedAt != nil {
			t.Errorf("未設定のはず: %v", got.ConfirmedAt)
		}
	})

	t.Run("すでに確定したイベントは、もう一度確定できず、確定日時は変わらない", func(t *testing.T) {
		repo := newRepo(t)
		_ = repo.Save(ctx, event("e1", "c1", 24))
		first := created.Add(time.Hour)
		_ = repo.Confirm(ctx, "e1", first)
		if err := repo.Confirm(ctx, "e1", first.Add(time.Hour)); !errors.Is(err, domain.ErrEventConfirmed) {
			t.Errorf("ErrEventConfirmed のはず: %v", err)
		}
		got, _ := repo.FindByID(ctx, "e1")
		if !got.ConfirmedAt.Equal(first) {
			t.Errorf("確定日時は最初のまま: %v", got.ConfirmedAt)
		}
	})

	t.Run("存在しないイベントは確定できない", func(t *testing.T) {
		repo := newRepo(t)
		if err := repo.Confirm(ctx, "none", created); !errors.Is(err, domain.ErrNotFound) {
			t.Errorf("ErrNotFound のはず: %v", err)
		}
	})

	t.Run("確定した後に保存し直しても、確定は取り消されない", func(t *testing.T) {
		repo := newRepo(t)
		_ = repo.Save(ctx, event("e1", "c1", 24))
		_ = repo.Confirm(ctx, "e1", created.Add(time.Hour))
		_ = repo.Save(ctx, event("e1", "c1", 25))
		got, _ := repo.FindByID(ctx, "e1")
		if got.ConfirmedAt == nil {
			t.Error("確定のままのはず")
		}
	})
}
