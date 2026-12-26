package event_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/enoro/eiger-webapp/miniapps/event/backend/internal/domain"
	"github.com/enoro/eiger-webapp/miniapps/event/backend/internal/domain/entity"
	"github.com/enoro/eiger-webapp/miniapps/event/backend/internal/testutil"
	"github.com/enoro/eiger-webapp/miniapps/event/backend/internal/usecase/event"
)

func newCreate(e *testutil.Env) *event.CreateUseCase {
	return event.NewCreate(e.Events, e.DefaultQuestions, e.EventQuestions, e.Members, e.Clock, e.IDs)
}

func validInput(memberID string) event.CreateInput {
	return event.CreateInput{
		CircleID: testutil.CircleID,
		MemberID: memberID,
		Content: entity.Content{
			Title:            "新歓BBQ",
			Date:             time.Date(2026, 12, 24, 0, 0, 0, 0, time.UTC),
			Description:      "みんなで焼肉",
			ParticipantNotes: "13時に駅前集合",
		},
	}
}

func TestCreate(t *testing.T) {
	ctx := context.Background()

	t.Run("サークルの管理者は、イベントを作れる", func(t *testing.T) {
		e := testutil.NewEnv()
		got, err := newCreate(e).Execute(ctx, validInput(testutil.Admin))
		if err != nil {
			t.Fatal(err)
		}
		if got.ID == "" || got.CircleID != testutil.CircleID || got.Title != "新歓BBQ" || got.ParticipantNotes != "13時に駅前集合" {
			t.Errorf("入力どおりのイベントのはず: %+v", got)
		}
		if saved, _ := e.Events.ListByCircle(ctx, testutil.CircleID); len(saved) != 1 || saved[0].ID != got.ID {
			t.Errorf("保存されているはず: %+v", saved)
		}
	})

	t.Run("作成日時と更新日時は、現在時刻になる", func(t *testing.T) {
		e := testutil.NewEnv()
		got, _ := newCreate(e).Execute(ctx, validInput(testutil.Admin))
		if !got.CreatedAt.Equal(e.Clock.T) || !got.UpdatedAt.Equal(e.Clock.T) {
			t.Errorf("現在時刻のはず: %v %v", got.CreatedAt, got.UpdatedAt)
		}
	})

	t.Run("イベントごとに、別の ID が発行される", func(t *testing.T) {
		e := testutil.NewEnv()
		a, _ := newCreate(e).Execute(ctx, validInput(testutil.Admin))
		b, _ := newCreate(e).Execute(ctx, validInput(testutil.Admin))
		if a.ID == b.ID {
			t.Errorf("ID が重複している: %s", a.ID)
		}
	})

	t.Run("一般メンバーは作れない", func(t *testing.T) {
		e := testutil.NewEnv()
		if _, err := newCreate(e).Execute(ctx, validInput(testutil.Member1)); !errors.Is(err, domain.ErrNotAdmin) {
			t.Errorf("ErrNotAdmin を期待: %v", err)
		}
	})

	t.Run("サークルのメンバーでない人は作れない", func(t *testing.T) {
		e := testutil.NewEnv()
		if _, err := newCreate(e).Execute(ctx, validInput(testutil.Outsider)); !errors.Is(err, domain.ErrNotAdmin) {
			t.Errorf("ErrNotAdmin を期待: %v", err)
		}
	})

	t.Run("別のサークルの管理者は、このサークルのイベントを作れない", func(t *testing.T) {
		e := testutil.NewEnv()
		e.Members.AddAdmin("circle-2", "admin-2")
		if _, err := newCreate(e).Execute(ctx, validInput("admin-2")); !errors.Is(err, domain.ErrNotAdmin) {
			t.Errorf("ErrNotAdmin を期待: %v", err)
		}
	})

	t.Run("タイトルが空だと、保存されずにエラーになる", func(t *testing.T) {
		e := testutil.NewEnv()
		in := validInput(testutil.Admin)
		in.Title = " "
		if _, err := newCreate(e).Execute(ctx, in); !errors.Is(err, domain.ErrTitleRequired) {
			t.Errorf("ErrTitleRequired を期待: %v", err)
		}
		if saved, _ := e.Events.ListByCircle(ctx, testutil.CircleID); len(saved) != 0 {
			t.Errorf("保存されないはず: %+v", saved)
		}
	})

	t.Run("サークルの標準の質問が、イベントの質問としてコピーされる", func(t *testing.T) {
		e := testutil.NewEnv()
		_, _ = event.NewSetDefaultQuestions(e.DefaultQuestions, e.Members).
			Execute(ctx, event.SetDefaultQuestionsInput{CircleID: testutil.CircleID, MemberID: testutil.Admin, Questions: standardQuestions()})

		created, err := newCreate(e).Execute(ctx, validInput(testutil.Admin))
		if err != nil {
			t.Fatal(err)
		}
		got, _ := event.NewListQuestions(e.Events, e.EventQuestions, e.Members).Execute(ctx, event.ListQuestionsInput{EventID: created.ID, MemberID: testutil.Member1})
		if len(got) != 2 || got[0].Label != "一言コメント" || got[1].Label != "レンタルの有無" || got[1].Kind != entity.KindSingleSelect ||
			len(got[1].Options) != 2 || !got[1].Required {
			t.Errorf("標準の質問と同じ内容(順序・種類・選択肢・必須)のはず: %+v", got)
		}
		if got[0].ID == "" || got[0].ID == got[1].ID {
			t.Errorf("質問ごとに別の ID が付くはず: %+v", got)
		}
	})

	t.Run("標準の質問を後から変えても、作成済みのイベントの質問は変わらない", func(t *testing.T) {
		e := testutil.NewEnv()
		setDefaults := event.NewSetDefaultQuestions(e.DefaultQuestions, e.Members)
		_, _ = setDefaults.Execute(ctx, event.SetDefaultQuestionsInput{CircleID: testutil.CircleID, MemberID: testutil.Admin, Questions: standardQuestions()})
		created, _ := newCreate(e).Execute(ctx, validInput(testutil.Admin))

		_, _ = setDefaults.Execute(ctx, event.SetDefaultQuestionsInput{CircleID: testutil.CircleID, MemberID: testutil.Admin,
			Questions: []entity.QuestionDraft{{Label: "全然違う質問", Kind: entity.KindText}}})

		got, _ := event.NewListQuestions(e.Events, e.EventQuestions, e.Members).Execute(ctx, event.ListQuestionsInput{EventID: created.ID, MemberID: testutil.Member1})
		if len(got) != 2 || got[0].Label != "一言コメント" {
			t.Errorf("作成時の 2 件のままのはず: %+v", got)
		}
		next, _ := newCreate(e).Execute(ctx, validInput(testutil.Admin))
		gotNext, _ := event.NewListQuestions(e.Events, e.EventQuestions, e.Members).Execute(ctx, event.ListQuestionsInput{EventID: next.ID, MemberID: testutil.Member1})
		if len(gotNext) != 1 || gotNext[0].Label != "全然違う質問" {
			t.Errorf("次のイベントは、新しい標準の質問のはず: %+v", gotNext)
		}
	})

	t.Run("標準の質問が未設定なら、質問のないイベントができる", func(t *testing.T) {
		e := testutil.NewEnv()
		created, _ := newCreate(e).Execute(ctx, validInput(testutil.Admin))
		got, err := event.NewListQuestions(e.Events, e.EventQuestions, e.Members).Execute(ctx, event.ListQuestionsInput{EventID: created.ID, MemberID: testutil.Member1})
		if err != nil || len(got) != 0 {
			t.Errorf("質問は 0 件のはず: %+v, %v", got, err)
		}
	})

	t.Run("入力が不正で作れなかったときは、質問もコピーされない", func(t *testing.T) {
		e := testutil.NewEnv()
		_, _ = event.NewSetDefaultQuestions(e.DefaultQuestions, e.Members).
			Execute(ctx, event.SetDefaultQuestionsInput{CircleID: testutil.CircleID, MemberID: testutil.Admin, Questions: standardQuestions()})
		in := validInput(testutil.Admin)
		in.Title = ""
		_, _ = newCreate(e).Execute(ctx, in)
		if got, _ := e.EventQuestions.ListByEvent(ctx, "id-1"); len(got) != 0 {
			t.Errorf("質問は保存されないはず: %+v", got)
		}
	})
}
