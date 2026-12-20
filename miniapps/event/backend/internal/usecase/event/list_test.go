package event_test

import (
	"context"
	"errors"
	"testing"

	"github.com/enoro/eiger-webapp/miniapps/event/backend/internal/domain"
	"github.com/enoro/eiger-webapp/miniapps/event/backend/internal/testutil"
	"github.com/enoro/eiger-webapp/miniapps/event/backend/internal/usecase/event"
)

func TestList(t *testing.T) {
	ctx := context.Background()
	list := func(e *testutil.Env) *event.ListUseCase { return event.NewList(e.Events, e.Members) }

	t.Run("メンバーは、自分のサークルのイベントだけを見られる", func(t *testing.T) {
		e := testutil.NewEnv()
		mine, _ := newCreate(e).Execute(ctx, validInput(testutil.Admin))
		e.Members.AddAdmin("circle-2", "admin-2")
		other := validInput("admin-2")
		other.CircleID = "circle-2"
		_, _ = newCreate(e).Execute(ctx, other)

		got, err := list(e).Execute(ctx, event.ListInput{CircleID: testutil.CircleID, MemberID: testutil.Member1})
		if err != nil || len(got) != 1 || got[0].ID != mine.ID {
			t.Errorf("自分のサークルの 1 件だけのはず: %+v, %v", got, err)
		}
	})

	t.Run("一覧には、ID・タイトル・日付・告知用の説明が出る", func(t *testing.T) {
		e := testutil.NewEnv()
		created, _ := newCreate(e).Execute(ctx, validInput(testutil.Admin))
		got, _ := list(e).Execute(ctx, event.ListInput{CircleID: testutil.CircleID, MemberID: testutil.Member1})
		if len(got) != 1 || got[0].ID != created.ID || got[0].Title != "新歓BBQ" || got[0].Description != "みんなで焼肉" || !got[0].Date.Equal(created.Date) {
			t.Errorf("作成した内容が出るはず: %+v", got)
		}
	})

	t.Run("参加者だけに見せる案内と LINE グループ URL は、一覧の型に含まれない", func(t *testing.T) {
		// 一覧(event.Summary)に、これらの項目が無いことは、型で保証している(漏らそうとするとコンパイルできない)。
		// ここでは、作成時に設定しても、一覧で取り出せる項目に現れないことの確認として、項目を列挙して比べる。
		e := testutil.NewEnv()
		in := validInput(testutil.Admin)
		url := "https://line.me/ti/g/abc"
		in.LineGroupURL = &url
		_, _ = newCreate(e).Execute(ctx, in)
		got, _ := list(e).Execute(ctx, event.ListInput{CircleID: testutil.CircleID, MemberID: testutil.Member1})
		want := event.Summary{ID: got[0].ID, Title: "新歓BBQ", Date: got[0].Date, Description: "みんなで焼肉"}
		if got[0] != want {
			t.Errorf("一覧の項目はこれだけのはず: %+v", got[0])
		}
	})

	t.Run("日付の新しい順に並ぶ", func(t *testing.T) {
		e := testutil.NewEnv()
		for _, day := range []int{10, 24, 17} {
			in := validInput(testutil.Admin)
			in.Date = in.Date.AddDate(0, 0, day-24)
			_, _ = newCreate(e).Execute(ctx, in)
		}
		got, _ := list(e).Execute(ctx, event.ListInput{CircleID: testutil.CircleID, MemberID: testutil.Member1})
		if len(got) != 3 || got[0].Date.Day() != 24 || got[1].Date.Day() != 17 || got[2].Date.Day() != 10 {
			t.Errorf("24, 17, 10 の順のはず: %+v", got)
		}
	})

	t.Run("イベントが無いサークルは、空の一覧になる", func(t *testing.T) {
		e := testutil.NewEnv()
		got, err := list(e).Execute(ctx, event.ListInput{CircleID: testutil.CircleID, MemberID: testutil.Member1})
		if err != nil || len(got) != 0 {
			t.Errorf("空のはず: %+v, %v", got, err)
		}
	})

	t.Run("サークルのメンバーでない人は見られない", func(t *testing.T) {
		e := testutil.NewEnv()
		_, err := list(e).Execute(ctx, event.ListInput{CircleID: testutil.CircleID, MemberID: testutil.Outsider})
		if !errors.Is(err, domain.ErrNotMember) {
			t.Errorf("ErrNotMember を期待: %v", err)
		}
	})
}
