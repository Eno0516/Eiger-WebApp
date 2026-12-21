package entity_test

import (
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/enoro/eiger-webapp/miniapps/event/backend/internal/domain"
	"github.com/enoro/eiger-webapp/miniapps/event/backend/internal/domain/entity"
)

func TestNormalizeAnswers(t *testing.T) {
	questions := []entity.Question{
		{ID: "comment", QuestionDraft: entity.QuestionDraft{Label: "一言", Kind: entity.KindText}},
		{ID: "rental", QuestionDraft: entity.QuestionDraft{Label: "レンタル", Kind: entity.KindSingleSelect, Options: []string{"あり", "なし"}, Required: true}},
		{ID: "food", QuestionDraft: entity.QuestionDraft{Label: "食べ物", Kind: entity.KindMultiSelect, Options: []string{"肉", "野菜", "魚"}}},
	}
	normalize := func(a map[string][]string) (map[string][]string, error) {
		return entity.NormalizeAnswers(questions, a)
	}

	t.Run("正常系", func(t *testing.T) {
		t.Run("答えた質問だけが残り、前後の空白は取り除かれる", func(t *testing.T) {
			got, err := normalize(map[string][]string{"comment": {"  よろしく  "}, "rental": {"あり"}})
			want := map[string][]string{"comment": {"よろしく"}, "rental": {"あり"}}
			if err != nil || !reflect.DeepEqual(got, want) {
				t.Errorf("got %+v, %v", got, err)
			}
		})
		t.Run("必須でない質問は、答えなくてよい(空の回答は、答えていない扱い)", func(t *testing.T) {
			got, err := normalize(map[string][]string{"rental": {"なし"}, "comment": {"   "}, "food": {}})
			if err != nil || len(got) != 1 {
				t.Errorf("rental だけのはず: %+v, %v", got, err)
			}
		})
		t.Run("複数選択は、複数の選択肢を答えられる", func(t *testing.T) {
			got, err := normalize(map[string][]string{"rental": {"あり"}, "food": {"肉", "魚"}})
			if err != nil || !reflect.DeepEqual(got["food"], []string{"肉", "魚"}) {
				t.Errorf("got %+v, %v", got, err)
			}
		})
	})

	t.Run("異常系", func(t *testing.T) {
		cases := []struct {
			name string
			in   map[string][]string
			want error
		}{
			{"必須の質問に答えていないと申し込めない", map[string][]string{"comment": {"あ"}}, domain.ErrAnswerRequired},
			{"必須の質問が空白だけでも、答えたことにならない", map[string][]string{"rental": {" "}}, domain.ErrAnswerRequired},
			{"存在しない質問には答えられない", map[string][]string{"rental": {"あり"}, "other": {"x"}}, domain.ErrUnknownQuestion},
			{"単一選択は、選択肢にないものを答えられない", map[string][]string{"rental": {"たぶん"}}, domain.ErrInvalidAnswer},
			{"単一選択は、2 つ答えられない", map[string][]string{"rental": {"あり", "なし"}}, domain.ErrInvalidAnswer},
			{"複数選択は、選択肢にないものを答えられない", map[string][]string{"rental": {"あり"}, "food": {"肉", "パン"}}, domain.ErrInvalidAnswer},
			{"複数選択は、同じ選択肢を重ねて答えられない", map[string][]string{"rental": {"あり"}, "food": {"肉", "肉"}}, domain.ErrInvalidAnswer},
			{"自由入力は、2 つ答えられない", map[string][]string{"rental": {"あり"}, "comment": {"a", "b"}}, domain.ErrInvalidAnswer},
			{"自由入力は、長すぎると答えられない", map[string][]string{"rental": {"あり"}, "comment": {strings.Repeat("あ", entity.MaxTextAnswerLength+1)}}, domain.ErrInvalidAnswer},
		}
		for _, c := range cases {
			t.Run(c.name, func(t *testing.T) {
				if _, err := normalize(c.in); !errors.Is(err, c.want) {
					t.Errorf("want %v, got %v", c.want, err)
				}
			})
		}
	})
}
