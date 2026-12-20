package repotest

import (
	"context"
	"reflect"
	"testing"

	"github.com/enoro/eiger-webapp/miniapps/event/backend/internal/domain/entity"
	"github.com/enoro/eiger-webapp/miniapps/event/backend/internal/domain/repository"
)

func drafts() []entity.QuestionDraft {
	return []entity.QuestionDraft{
		{Label: "一言コメント", Kind: entity.KindText},
		{Label: "レンタル", Kind: entity.KindSingleSelect, Options: []string{"あり", "なし"}, Required: true},
		{Label: "食べ物", Kind: entity.KindMultiSelect, Options: []string{"肉", "野菜", "魚"}},
	}
}

// RunDefaultQuestionRepositoryContract は DefaultQuestionRepository の契約テスト。
func RunDefaultQuestionRepositoryContract(t *testing.T, newRepo func(t *testing.T) repository.DefaultQuestionRepository) {
	ctx := context.Background()

	t.Run("置き換えた質問を、設定した順・すべての項目そのままで取得できる", func(t *testing.T) {
		repo := newRepo(t)
		if err := repo.Replace(ctx, "circle-1", drafts()); err != nil {
			t.Fatal(err)
		}
		got, err := repo.List(ctx, "circle-1")
		if err != nil || !reflect.DeepEqual(got, drafts()) {
			t.Errorf("保存した内容と一致しない: %+v, %v", got, err)
		}
	})

	t.Run("未設定のサークルは、空になる", func(t *testing.T) {
		got, err := newRepo(t).List(ctx, "circle-1")
		if err != nil || len(got) != 0 {
			t.Errorf("空のはず: %+v, %v", got, err)
		}
	})

	t.Run("置き換えると、前の質問は残らない", func(t *testing.T) {
		repo := newRepo(t)
		_ = repo.Replace(ctx, "circle-1", drafts())
		next := []entity.QuestionDraft{{Label: "新しい質問", Kind: entity.KindText}}
		if err := repo.Replace(ctx, "circle-1", next); err != nil {
			t.Fatal(err)
		}
		got, _ := repo.List(ctx, "circle-1")
		if !reflect.DeepEqual(got, next) {
			t.Errorf("新しい 1 件だけのはず: %+v", got)
		}
	})

	t.Run("空で置き換えると、質問がなくなる", func(t *testing.T) {
		repo := newRepo(t)
		_ = repo.Replace(ctx, "circle-1", drafts())
		if err := repo.Replace(ctx, "circle-1", nil); err != nil {
			t.Fatal(err)
		}
		if got, _ := repo.List(ctx, "circle-1"); len(got) != 0 {
			t.Errorf("空のはず: %+v", got)
		}
	})

	t.Run("サークルごとに分かれている", func(t *testing.T) {
		repo := newRepo(t)
		_ = repo.Replace(ctx, "circle-1", drafts())
		_ = repo.Replace(ctx, "circle-2", drafts()[:1])
		a, _ := repo.List(ctx, "circle-1")
		b, _ := repo.List(ctx, "circle-2")
		if len(a) != 3 || len(b) != 1 {
			t.Errorf("3 件と 1 件のはず: %d, %d", len(a), len(b))
		}
	})
}

// RunEventQuestionRepositoryContract は EventQuestionRepository の契約テスト。
func RunEventQuestionRepositoryContract(t *testing.T, newRepo func(t *testing.T) repository.EventQuestionRepository) {
	ctx := context.Background()
	questions := func(prefix string) []entity.Question {
		var out []entity.Question
		for i, d := range drafts() {
			out = append(out, entity.Question{ID: prefix + string(rune('a'+i)), QuestionDraft: d})
		}
		return out
	}

	t.Run("置き換えた質問を、設定した順・ID・すべての項目そのままで取得できる", func(t *testing.T) {
		repo := newRepo(t)
		if err := repo.Replace(ctx, "e1", questions("q")); err != nil {
			t.Fatal(err)
		}
		got, err := repo.ListByEvent(ctx, "e1")
		if err != nil || !reflect.DeepEqual(got, questions("q")) {
			t.Errorf("保存した内容と一致しない: %+v, %v", got, err)
		}
	})

	t.Run("質問がないイベントは、空になる", func(t *testing.T) {
		got, err := newRepo(t).ListByEvent(ctx, "e1")
		if err != nil || len(got) != 0 {
			t.Errorf("空のはず: %+v, %v", got, err)
		}
	})

	t.Run("置き換えると、前の質問は残らない(ID が変わってもよい)", func(t *testing.T) {
		repo := newRepo(t)
		_ = repo.Replace(ctx, "e1", questions("q"))
		next := []entity.Question{{ID: "z", QuestionDraft: entity.QuestionDraft{Label: "新しい質問", Kind: entity.KindText}}}
		if err := repo.Replace(ctx, "e1", next); err != nil {
			t.Fatal(err)
		}
		got, _ := repo.ListByEvent(ctx, "e1")
		if !reflect.DeepEqual(got, next) {
			t.Errorf("新しい 1 件だけのはず: %+v", got)
		}
	})

	t.Run("イベントごとに分かれている", func(t *testing.T) {
		repo := newRepo(t)
		_ = repo.Replace(ctx, "e1", questions("p"))
		_ = repo.Replace(ctx, "e2", questions("q")[:1])
		a, _ := repo.ListByEvent(ctx, "e1")
		b, _ := repo.ListByEvent(ctx, "e2")
		if len(a) != 3 || len(b) != 1 {
			t.Errorf("3 件と 1 件のはず: %d, %d", len(a), len(b))
		}
	})

	t.Run("途中で失敗した置き換えは、前の質問をそのまま残す", func(t *testing.T) {
		repo := newRepo(t)
		_ = repo.Replace(ctx, "e1", questions("q"))
		// 同じ ID の質問が 2 つあると、どの実装でも途中で失敗する(ID は一意)。
		dup := []entity.Question{
			{ID: "same", QuestionDraft: entity.QuestionDraft{Label: "A", Kind: entity.KindText}},
			{ID: "same", QuestionDraft: entity.QuestionDraft{Label: "B", Kind: entity.KindText}},
		}
		if err := repo.Replace(ctx, "e1", dup); err == nil {
			t.Fatal("ID が重複した置き換えは、エラーになるはず")
		}
		got, _ := repo.ListByEvent(ctx, "e1")
		if !reflect.DeepEqual(got, questions("q")) {
			t.Errorf("前の質問が残っているはず: %+v", got)
		}
	})
}
