package entity_test

import (
	"errors"
	"testing"

	"github.com/enoro/eiger-webapp/miniapps/event/backend/internal/domain"
	"github.com/enoro/eiger-webapp/miniapps/event/backend/internal/domain/entity"
)

func TestQuestionDraft_Normalize(t *testing.T) {
	t.Run("自由入力の質問は、文言だけで作れる", func(t *testing.T) {
		got, err := entity.QuestionDraft{Label: "一言コメント", Kind: entity.KindText}.Normalize()
		if err != nil || got.Label != "一言コメント" || got.Kind != entity.KindText || got.Required {
			t.Errorf("作れるはず(必須ではない): %+v %v", got, err)
		}
	})

	t.Run("単一選択・複数選択の質問は、選択肢があれば作れる", func(t *testing.T) {
		for _, kind := range []entity.QuestionKind{entity.KindSingleSelect, entity.KindMultiSelect} {
			got, err := entity.QuestionDraft{Label: "レンタル", Kind: kind, Options: []string{"あり", "なし"}, Required: true}.Normalize()
			if err != nil || len(got.Options) != 2 || !got.Required {
				t.Errorf("%s は作れるはず: %+v %v", kind, got, err)
			}
		}
	})

	t.Run("文言の前後の空白は取り除かれ、空だと作れない", func(t *testing.T) {
		got, _ := entity.QuestionDraft{Label: "  一言 ", Kind: entity.KindText}.Normalize()
		if got.Label != "一言" {
			t.Errorf("空白が残っている: %q", got.Label)
		}
		for _, label := range []string{"", "  ", "\n"} {
			if _, err := (entity.QuestionDraft{Label: label, Kind: entity.KindText}).Normalize(); !errors.Is(err, domain.ErrQuestionLabelRequired) {
				t.Errorf("%q は ErrQuestionLabelRequired のはず: %v", label, err)
			}
		}
	})

	t.Run("知らない種類の質問は作れない", func(t *testing.T) {
		for _, kind := range []entity.QuestionKind{"", "number", "TEXT"} {
			if _, err := (entity.QuestionDraft{Label: "質問", Kind: kind}).Normalize(); !errors.Is(err, domain.ErrInvalidQuestionKind) {
				t.Errorf("%q は ErrInvalidQuestionKind のはず: %v", kind, err)
			}
		}
	})

	t.Run("選択式の質問は、選択肢が 1 つ以上ないと作れない", func(t *testing.T) {
		for _, kind := range []entity.QuestionKind{entity.KindSingleSelect, entity.KindMultiSelect} {
			if _, err := (entity.QuestionDraft{Label: "質問", Kind: kind}).Normalize(); !errors.Is(err, domain.ErrOptionsRequired) {
				t.Errorf("%s は ErrOptionsRequired のはず: %v", kind, err)
			}
		}
	})

	t.Run("選択肢の前後の空白は取り除かれ、空の選択肢や重複した選択肢は作れない", func(t *testing.T) {
		got, _ := entity.QuestionDraft{Label: "質問", Kind: entity.KindSingleSelect, Options: []string{" あり ", "なし"}}.Normalize()
		if got.Options[0] != "あり" {
			t.Errorf("空白が残っている: %q", got.Options)
		}
		for _, opts := range [][]string{{"あり", ""}, {"あり", "  "}, {"あり", "あり"}, {"あり", " あり "}} {
			if _, err := (entity.QuestionDraft{Label: "質問", Kind: entity.KindSingleSelect, Options: opts}).Normalize(); !errors.Is(err, domain.ErrInvalidOption) {
				t.Errorf("%q は ErrInvalidOption のはず: %v", opts, err)
			}
		}
	})

	t.Run("自由入力の質問に、選択肢は設定できない", func(t *testing.T) {
		if _, err := (entity.QuestionDraft{Label: "質問", Kind: entity.KindText, Options: []string{"あり"}}).Normalize(); !errors.Is(err, domain.ErrOptionsNotAllowed) {
			t.Errorf("ErrOptionsNotAllowed のはず: %v", err)
		}
	})

	t.Run("整えた結果は、元の選択肢の配列を共有しない", func(t *testing.T) {
		opts := []string{"あり", "なし"}
		got, _ := entity.QuestionDraft{Label: "質問", Kind: entity.KindSingleSelect, Options: opts}.Normalize()
		got.Options[0] = "変更"
		if opts[0] != "あり" {
			t.Error("元の配列が書き換わっている")
		}
	})
}

func TestNormalizeDrafts(t *testing.T) {
	t.Run("順序を保ったまま、すべて整える", func(t *testing.T) {
		got, err := entity.NormalizeDrafts([]entity.QuestionDraft{
			{Label: " A ", Kind: entity.KindText},
			{Label: "B", Kind: entity.KindSingleSelect, Options: []string{"x"}},
		})
		if err != nil || len(got) != 2 || got[0].Label != "A" || got[1].Label != "B" {
			t.Errorf("A, B の順のはず: %+v %v", got, err)
		}
	})

	t.Run("1 つでも不正なら、全体がエラーになる", func(t *testing.T) {
		_, err := entity.NormalizeDrafts([]entity.QuestionDraft{{Label: "A", Kind: entity.KindText}, {Label: "", Kind: entity.KindText}})
		if !errors.Is(err, domain.ErrQuestionLabelRequired) {
			t.Errorf("ErrQuestionLabelRequired のはず: %v", err)
		}
	})

	t.Run("質問が 0 件でもよい", func(t *testing.T) {
		got, err := entity.NormalizeDrafts(nil)
		if err != nil || len(got) != 0 {
			t.Errorf("空のはず: %+v %v", got, err)
		}
	})
}
