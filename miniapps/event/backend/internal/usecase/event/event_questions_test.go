package event_test

import (
	"context"
	"errors"
	"testing"

	"github.com/enoro/eiger-webapp/miniapps/event/backend/internal/domain"
	"github.com/enoro/eiger-webapp/miniapps/event/backend/internal/domain/entity"
	"github.com/enoro/eiger-webapp/miniapps/event/backend/internal/testutil"
	"github.com/enoro/eiger-webapp/miniapps/event/backend/internal/usecase/event"
)

func TestSetQuestions(t *testing.T) {
	ctx := context.Background()
	setup := func(t *testing.T) (*testutil.Env, string) {
		t.Helper()
		e := testutil.NewEnv()
		created, err := newCreate(e).Execute(ctx, validInput(testutil.Admin))
		if err != nil {
			t.Fatal(err)
		}
		return e, created.ID
	}
	set := func(e *testutil.Env) *event.SetQuestionsUseCase {
		return event.NewSetQuestions(e.Events, e.EventQuestions, e.Applications, e.Members, e.IDs)
	}
	list := func(e *testutil.Env) *event.ListQuestionsUseCase {
		return event.NewListQuestions(e.Events, e.EventQuestions, e.Members)
	}

	t.Run("管理者は、イベントの質問を、追加・削除・並べ替えできる", func(t *testing.T) {
		e, id := setup(t)
		_, err := set(e).Execute(ctx, event.SetQuestionsInput{EventID: id, MemberID: testutil.Admin, Questions: standardQuestions()})
		if err != nil {
			t.Fatal(err)
		}
		// 並べ替えて、1 件削除し、1 件追加する。
		next := []entity.QuestionDraft{
			{Label: "アレルギー", Kind: entity.KindText},
			standardQuestions()[1],
		}
		got, err := set(e).Execute(ctx, event.SetQuestionsInput{EventID: id, MemberID: testutil.Admin, Questions: next})
		if err != nil || len(got) != 2 || got[0].Label != "アレルギー" || got[1].Label != "レンタルの有無" {
			t.Errorf("設定した順の 2 件のはず: %+v, %v", got, err)
		}
		read, _ := list(e).Execute(ctx, event.ListQuestionsInput{EventID: id, MemberID: testutil.Member1})
		if len(read) != 2 || read[0].Label != "アレルギー" {
			t.Errorf("保存されているはず: %+v", read)
		}
	})

	t.Run("質問ごとに、別の ID が発行される", func(t *testing.T) {
		e, id := setup(t)
		got, _ := set(e).Execute(ctx, event.SetQuestionsInput{EventID: id, MemberID: testutil.Admin, Questions: standardQuestions()})
		if len(got) != 2 || got[0].ID == "" || got[0].ID == got[1].ID {
			t.Errorf("ID が別々のはず: %+v", got)
		}
	})

	t.Run("参加申込が入った後は、変更できず、質問はそのまま残る", func(t *testing.T) {
		e, id := setup(t)
		_, _ = set(e).Execute(ctx, event.SetQuestionsInput{EventID: id, MemberID: testutil.Admin, Questions: standardQuestions()})
		e.Applications.Add(id)

		_, err := set(e).Execute(ctx, event.SetQuestionsInput{EventID: id, MemberID: testutil.Admin, Questions: nil})
		if !errors.Is(err, domain.ErrQuestionsLocked) {
			t.Errorf("ErrQuestionsLocked を期待: %v", err)
		}
		if read, _ := list(e).Execute(ctx, event.ListQuestionsInput{EventID: id, MemberID: testutil.Admin}); len(read) != 2 {
			t.Errorf("変更前の 2 件のままのはず: %+v", read)
		}
	})

	t.Run("別のイベントに申込が入っていても、このイベントは変更できる", func(t *testing.T) {
		e, id := setup(t)
		other, _ := newCreate(e).Execute(ctx, validInput(testutil.Admin))
		e.Applications.Add(other.ID)
		if _, err := set(e).Execute(ctx, event.SetQuestionsInput{EventID: id, MemberID: testutil.Admin, Questions: standardQuestions()}); err != nil {
			t.Errorf("変更できるはず: %v", err)
		}
	})

	t.Run("不正な質問が 1 つでもあると、何も変わらない", func(t *testing.T) {
		e, id := setup(t)
		_, _ = set(e).Execute(ctx, event.SetQuestionsInput{EventID: id, MemberID: testutil.Admin, Questions: standardQuestions()})
		bad := []entity.QuestionDraft{{Label: "OK", Kind: entity.KindText}, {Label: "", Kind: entity.KindText}}
		if _, err := set(e).Execute(ctx, event.SetQuestionsInput{EventID: id, MemberID: testutil.Admin, Questions: bad}); !errors.Is(err, domain.ErrQuestionLabelRequired) {
			t.Errorf("ErrQuestionLabelRequired を期待: %v", err)
		}
		if read, _ := list(e).Execute(ctx, event.ListQuestionsInput{EventID: id, MemberID: testutil.Admin}); len(read) != 2 {
			t.Errorf("変更前の 2 件のままのはず: %+v", read)
		}
	})

	t.Run("一般メンバー・部外者・別サークルの管理者は、変更できない", func(t *testing.T) {
		e, id := setup(t)
		e.Members.AddAdmin("circle-2", "admin-2")
		for _, who := range []string{testutil.Member1, testutil.Outsider, "admin-2"} {
			_, err := set(e).Execute(ctx, event.SetQuestionsInput{EventID: id, MemberID: who, Questions: standardQuestions()})
			if !errors.Is(err, domain.ErrNotAdmin) {
				t.Errorf("%s は ErrNotAdmin のはず: %v", who, err)
			}
		}
	})

	t.Run("存在しないイベントは、ErrNotFound になる", func(t *testing.T) {
		e, _ := setup(t)
		if _, err := set(e).Execute(ctx, event.SetQuestionsInput{EventID: "none", MemberID: testutil.Admin}); !errors.Is(err, domain.ErrNotFound) {
			t.Errorf("ErrNotFound を期待: %v", err)
		}
		if _, err := list(e).Execute(ctx, event.ListQuestionsInput{EventID: "none", MemberID: testutil.Admin}); !errors.Is(err, domain.ErrNotFound) {
			t.Errorf("ErrNotFound を期待: %v", err)
		}
	})
}

func TestListQuestions(t *testing.T) {
	ctx := context.Background()
	e := testutil.NewEnv()
	created, _ := newCreate(e).Execute(ctx, validInput(testutil.Admin))
	_, _ = event.NewSetQuestions(e.Events, e.EventQuestions, e.Applications, e.Members, e.IDs).
		Execute(ctx, event.SetQuestionsInput{EventID: created.ID, MemberID: testutil.Admin, Questions: standardQuestions()})
	list := event.NewListQuestions(e.Events, e.EventQuestions, e.Members)

	t.Run("サークルのメンバーは、質問を設定した順で見られる", func(t *testing.T) {
		got, err := list.Execute(ctx, event.ListQuestionsInput{EventID: created.ID, MemberID: testutil.Member1})
		if err != nil || len(got) != 2 || got[0].Label != "一言コメント" || got[1].Label != "レンタルの有無" {
			t.Errorf("設定した順の 2 件のはず: %+v, %v", got, err)
		}
	})

	t.Run("サークルのメンバーでない人は見られない", func(t *testing.T) {
		if _, err := list.Execute(ctx, event.ListQuestionsInput{EventID: created.ID, MemberID: testutil.Outsider}); !errors.Is(err, domain.ErrNotMember) {
			t.Errorf("ErrNotMember を期待: %v", err)
		}
	})
}
