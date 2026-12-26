package event_test

import (
	"context"
	"errors"
	"reflect"
	"testing"

	"github.com/enoro/eiger-webapp/miniapps/event/backend/internal/domain"
	"github.com/enoro/eiger-webapp/miniapps/event/backend/internal/domain/entity"
	"github.com/enoro/eiger-webapp/miniapps/event/backend/internal/testutil"
	"github.com/enoro/eiger-webapp/miniapps/event/backend/internal/usecase/event"
)

// 一言コメントと、レンタルの有無(あり/なし)の、標準の質問。
func standardQuestions() []entity.QuestionDraft {
	return []entity.QuestionDraft{
		{Label: "一言コメント", Kind: entity.KindText},
		{Label: "レンタルの有無", Kind: entity.KindSingleSelect, Options: []string{"あり", "なし"}, Required: true},
	}
}

func TestSetDefaultQuestions(t *testing.T) {
	ctx := context.Background()
	set := func(e *testutil.Env) *event.SetDefaultQuestionsUseCase {
		return event.NewSetDefaultQuestions(e.DefaultQuestions, e.Members)
	}
	list := func(e *testutil.Env) *event.ListDefaultQuestionsUseCase {
		return event.NewListDefaultQuestions(e.DefaultQuestions, e.Members)
	}

	t.Run("サークルの管理者は、標準の質問を設定でき、設定した順で読める", func(t *testing.T) {
		e := testutil.NewEnv()
		_, err := set(e).Execute(ctx, event.SetDefaultQuestionsInput{CircleID: testutil.CircleID, MemberID: testutil.Admin, Questions: standardQuestions()})
		if err != nil {
			t.Fatal(err)
		}
		got, err := list(e).Execute(ctx, event.ListDefaultQuestionsInput{CircleID: testutil.CircleID, MemberID: testutil.Admin})
		if err != nil || !reflect.DeepEqual(got, standardQuestions()) {
			t.Errorf("設定した内容のはず: %+v, %v", got, err)
		}
	})

	t.Run("設定し直すと、前の標準の質問はまるごと置き換わる", func(t *testing.T) {
		e := testutil.NewEnv()
		in := event.SetDefaultQuestionsInput{CircleID: testutil.CircleID, MemberID: testutil.Admin, Questions: standardQuestions()}
		_, _ = set(e).Execute(ctx, in)
		in.Questions = standardQuestions()[:1]
		_, _ = set(e).Execute(ctx, in)
		got, _ := list(e).Execute(ctx, event.ListDefaultQuestionsInput{CircleID: testutil.CircleID, MemberID: testutil.Admin})
		if len(got) != 1 || got[0].Label != "一言コメント" {
			t.Errorf("1 件だけのはず: %+v", got)
		}
	})

	t.Run("不正な質問が 1 つでもあると、何も変わらない", func(t *testing.T) {
		e := testutil.NewEnv()
		in := event.SetDefaultQuestionsInput{CircleID: testutil.CircleID, MemberID: testutil.Admin, Questions: standardQuestions()}
		_, _ = set(e).Execute(ctx, in)
		in.Questions = []entity.QuestionDraft{{Label: "OK", Kind: entity.KindText}, {Label: "選択肢なし", Kind: entity.KindSingleSelect}}
		if _, err := set(e).Execute(ctx, in); !errors.Is(err, domain.ErrOptionsRequired) {
			t.Errorf("ErrOptionsRequired を期待: %v", err)
		}
		got, _ := list(e).Execute(ctx, event.ListDefaultQuestionsInput{CircleID: testutil.CircleID, MemberID: testutil.Admin})
		if !reflect.DeepEqual(got, standardQuestions()) {
			t.Errorf("前の内容のままのはず: %+v", got)
		}
	})

	t.Run("一般メンバー・部外者・別サークルの管理者は、設定も閲覧もできない", func(t *testing.T) {
		e := testutil.NewEnv()
		e.Members.AddAdmin("circle-2", "admin-2")
		for _, who := range []string{testutil.Member1, testutil.Outsider, "admin-2"} {
			_, err := set(e).Execute(ctx, event.SetDefaultQuestionsInput{CircleID: testutil.CircleID, MemberID: who, Questions: standardQuestions()})
			if !errors.Is(err, domain.ErrNotAdmin) {
				t.Errorf("%s の設定は ErrNotAdmin のはず: %v", who, err)
			}
			_, err = list(e).Execute(ctx, event.ListDefaultQuestionsInput{CircleID: testutil.CircleID, MemberID: who})
			if !errors.Is(err, domain.ErrNotAdmin) {
				t.Errorf("%s の閲覧は ErrNotAdmin のはず: %v", who, err)
			}
		}
	})

	t.Run("サークルごとに、別の標準の質問を持てる", func(t *testing.T) {
		e := testutil.NewEnv()
		e.Members.AddAdmin("circle-2", "admin-2")
		_, _ = set(e).Execute(ctx, event.SetDefaultQuestionsInput{CircleID: testutil.CircleID, MemberID: testutil.Admin, Questions: standardQuestions()})
		got, _ := list(e).Execute(ctx, event.ListDefaultQuestionsInput{CircleID: "circle-2", MemberID: "admin-2"})
		if len(got) != 0 {
			t.Errorf("circle-2 は未設定のはず: %+v", got)
		}
	})
}
