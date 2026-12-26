package event_test

import (
	"context"
	"errors"
	"testing"

	"github.com/enoro/eiger-webapp/miniapps/event/backend/internal/domain"
	"github.com/enoro/eiger-webapp/miniapps/event/backend/internal/testutil"
	"github.com/enoro/eiger-webapp/miniapps/event/backend/internal/usecase/event"
)

// laterApplied は、1 回目の問い合わせには「申込なし」、2 回目以降には「申込あり」と答える。
// 「申込がないと確かめた後、置き換える前に、申込が入った」状況を作る。
type laterApplied struct{ calls int }

func (a *laterApplied) HasApplications(context.Context, string) (bool, error) {
	a.calls++
	return a.calls > 1, nil
}

func TestSetQuestions_確認と置き換えの間に申込が入った場合(t *testing.T) {
	ctx := context.Background()
	e := testutil.NewEnv()
	created, _ := newCreate(e).Execute(ctx, validInput(testutil.Admin))
	before, err := event.NewSetQuestions(e.Events, e.EventQuestions, e.Applications, e.Members, e.IDs).
		Execute(ctx, event.SetQuestionsInput{EventID: created.ID, MemberID: testutil.Admin, Questions: standardQuestions()})
	if err != nil {
		t.Fatal(err)
	}

	t.Run("変更できなかったことになり、前の質問がそのまま残る", func(t *testing.T) {
		uc := event.NewSetQuestions(e.Events, e.EventQuestions, &laterApplied{}, e.Members, e.IDs)
		_, err := uc.Execute(ctx, event.SetQuestionsInput{EventID: created.ID, MemberID: testutil.Admin, Questions: nil})
		if !errors.Is(err, domain.ErrQuestionsLocked) {
			t.Errorf("ErrQuestionsLocked を期待: %v", err)
		}
		after, _ := e.EventQuestions.ListByEvent(ctx, created.ID)
		if len(after) != len(before) || after[0].ID != before[0].ID || after[1].ID != before[1].ID {
			t.Errorf("前の質問(ID も同じ)のままのはず: %+v", after)
		}
	})
}
