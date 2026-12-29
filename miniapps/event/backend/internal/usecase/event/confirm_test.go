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

func (p *participationEnv) confirm(who string) error {
	return event.NewConfirm(p.Events, p.Members, p.Clock).Execute(context.Background(), event.ConfirmInput{EventID: p.EventID, MemberID: who})
}

// confirmed は、member-1 が参加可、member-2 が申込中の状態で、管理者がイベントを確定した状態にする。
func (p *participationEnv) confirmed(t *testing.T) {
	t.Helper()
	p.appliedBy(t)
	p.decideAs(t, entity.StatusConfirmed, testutil.Member1)
	if err := p.confirm(testutil.Admin); err != nil {
		t.Fatal(err)
	}
}

func TestConfirm(t *testing.T) {
	ctx := context.Background()

	t.Run("正常系", func(t *testing.T) {
		t.Run("管理者はイベントを確定でき、確定日時が付く", func(t *testing.T) {
			p := newParticipationEnv(t)
			if err := p.confirm(testutil.Admin); err != nil {
				t.Fatal(err)
			}
			e, _ := p.Events.FindByID(ctx, p.EventID)
			if e.ConfirmedAt == nil || !e.ConfirmedAt.Equal(p.Clock.T) {
				t.Errorf("確定日時が付くはず: %v", e.ConfirmedAt)
			}
		})
	})

	t.Run("異常系", func(t *testing.T) {
		t.Run("管理者以外は確定できない", func(t *testing.T) {
			p := newParticipationEnv(t)
			err := p.confirm(testutil.Member1)
			e, _ := p.Events.FindByID(ctx, p.EventID)
			if !errors.Is(err, domain.ErrNotAdmin) || e.IsConfirmed() {
				t.Errorf("err = %v, confirmed = %v", err, e.IsConfirmed())
			}
		})

		t.Run("二重には確定できない", func(t *testing.T) {
			p := newParticipationEnv(t)
			_ = p.confirm(testutil.Admin)
			if err := p.confirm(testutil.Admin); !errors.Is(err, domain.ErrEventConfirmed) {
				t.Errorf("err = %v", err)
			}
		})

		t.Run("存在しないイベントは見つからない", func(t *testing.T) {
			p := newParticipationEnv(t)
			err := event.NewConfirm(p.Events, p.Members, p.Clock).Execute(ctx, event.ConfirmInput{EventID: "none", MemberID: testutil.Admin})
			if !errors.Is(err, domain.ErrNotFound) {
				t.Errorf("err = %v", err)
			}
		})
	})
}

func TestConfirm_確定後は変更できない(t *testing.T) {
	ctx := context.Background()

	t.Run("確定後は、新しく申し込めない", func(t *testing.T) {
		p := newParticipationEnv(t)
		p.confirmed(t)
		p.Members.AddMember(testutil.CircleID, "member-3")
		err := p.apply().Execute(ctx, event.ApplyInput{EventID: p.EventID, MemberID: "member-3", Answers: p.answers("あり")})
		if !errors.Is(err, domain.ErrEventConfirmed) {
			t.Errorf("err = %v", err)
		}
		if _, err := p.Participations.Find(ctx, p.EventID, "member-3"); !errors.Is(err, domain.ErrNotFound) {
			t.Error("申込は保存されないはず")
		}
	})

	t.Run("確定後は、回答を変更できない(申込中の人も、参加可の人も)", func(t *testing.T) {
		p := newParticipationEnv(t)
		p.confirmed(t)
		for _, m := range []string{testutil.Member1, "member-2"} {
			err := event.NewUpdateAnswers(p.Events, p.EventQuestions, p.Participations, p.Members, p.Clock).
				Execute(ctx, event.UpdateAnswersInput{EventID: p.EventID, MemberID: m, Answers: p.answers("なし")})
			if !errors.Is(err, domain.ErrEventConfirmed) {
				t.Errorf("%s: err = %v", m, err)
			}
		}
	})

	t.Run("確定後は、参加可・見送りを更新できない", func(t *testing.T) {
		p := newParticipationEnv(t)
		p.withLineGroup(t, lineURL)
		p.confirmed(t)
		err := p.decide().Execute(ctx, event.DecideParticipantsInput{EventID: p.EventID, MemberID: testutil.Admin, UserIDs: []string{"member-2"}, Status: entity.StatusConfirmed})
		if !errors.Is(err, domain.ErrEventConfirmed) || p.statusOf(t, "member-2") != entity.StatusApplied {
			t.Errorf("err = %v", err)
		}
		if len(p.Messenger.Sent) != 1 {
			t.Errorf("確定後に新たな通知は送らない: %+v", p.Messenger.Sent)
		}
	})

	t.Run("確定後は、質問を変更できない", func(t *testing.T) {
		p := newParticipationEnv(t)
		if err := p.confirm(testutil.Admin); err != nil {
			t.Fatal(err)
		}
		_, err := event.NewSetQuestions(p.Events, p.EventQuestions, p.Participations, p.Members, p.IDs).
			Execute(ctx, event.SetQuestionsInput{EventID: p.EventID, MemberID: testutil.Admin, Questions: standardQuestions()})
		if !errors.Is(err, domain.ErrEventConfirmed) {
			t.Errorf("err = %v", err)
		}
	})
}

func TestConfirm_確定後のイベントページ(t *testing.T) {
	ctx := context.Background()

	t.Run("確定前は、確定していないと伝わる", func(t *testing.T) {
		p := newParticipationEnv(t)
		v, _ := p.get().Execute(ctx, event.GetInput{EventID: p.EventID, MemberID: testutil.Member1})
		if v.Confirmed {
			t.Error("確定前のはず")
		}
	})

	t.Run("確定後も、見ることはでき、確定済みと伝わる(参加可の人には参加者限定の内容も見える)", func(t *testing.T) {
		p := newParticipationEnv(t)
		p.confirmed(t)
		v, err := p.get().Execute(ctx, event.GetInput{EventID: p.EventID, MemberID: testutil.Member1})
		if err != nil || !v.Confirmed || v.State != event.StateConfirmed || v.Participant == nil {
			t.Errorf("v = %+v, err = %v", v, err)
		}
	})
}
