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

func (p *participationEnv) listParticipants() *event.ListParticipantsUseCase {
	return event.NewListParticipants(p.Events, p.Participations, p.Members, p.Nicknames)
}

func (p *participationEnv) decide() *event.DecideParticipantsUseCase {
	return event.NewDecideParticipants(p.Events, p.Participations, p.Members, p.Clock, p.Messenger)
}

// appliedBy は、member-1 と member-2 が、レンタルの有無を答えて申し込んだ状態にする。
func (p *participationEnv) appliedBy(t *testing.T) {
	t.Helper()
	for _, m := range []string{testutil.Member1, "member-2"} {
		in := event.ApplyInput{EventID: p.EventID, MemberID: m, Answers: p.answers("あり")}
		if err := p.apply().Execute(context.Background(), in); err != nil {
			t.Fatal(err)
		}
	}
}

func (p *participationEnv) statusOf(t *testing.T, userID string) entity.ParticipationStatus {
	t.Helper()
	got, err := p.Participations.Find(context.Background(), p.EventID, userID)
	if err != nil {
		t.Fatal(err)
	}
	return got.Status
}

func TestListParticipants(t *testing.T) {
	ctx := context.Background()

	t.Run("正常系", func(t *testing.T) {
		t.Run("管理者は、申込者を、あだ名・状態・回答つきで、申し込んだ順に見られる", func(t *testing.T) {
			p := newParticipationEnv(t)
			p.appliedBy(t)
			got, err := p.listParticipants().Execute(ctx, event.ListParticipantsInput{EventID: p.EventID, MemberID: testutil.Admin})
			if err != nil {
				t.Fatal(err)
			}
			want := []event.ParticipantSummary{
				{UserID: testutil.Member1, Nickname: "めんばー", Status: entity.StatusApplied, Answers: p.answers("あり"), AppliedAt: p.Clock.T},
				{UserID: "member-2", Nickname: "つぎのひと", Status: entity.StatusApplied, Answers: p.answers("あり"), AppliedAt: p.Clock.T},
			}
			if !reflect.DeepEqual(got, want) {
				t.Errorf("got %+v\nwant %+v", got, want)
			}
		})

		t.Run("あだ名が分からない人は「名前未設定」と表示する", func(t *testing.T) {
			p := newParticipationEnv(t)
			p.appliedBy(t)
			delete(p.Nicknames, "member-2")
			got, _ := p.listParticipants().Execute(ctx, event.ListParticipantsInput{EventID: p.EventID, MemberID: testutil.Admin})
			if got[1].Nickname != "名前未設定" {
				t.Errorf("Nickname = %q", got[1].Nickname)
			}
		})

		t.Run("申込者がいなければ、空の一覧を返す", func(t *testing.T) {
			p := newParticipationEnv(t)
			got, err := p.listParticipants().Execute(ctx, event.ListParticipantsInput{EventID: p.EventID, MemberID: testutil.Admin})
			if err != nil || got == nil || len(got) != 0 {
				t.Errorf("got %#v, %v", got, err)
			}
		})
	})

	t.Run("異常系", func(t *testing.T) {
		t.Run("管理者以外は、申込者を見られない", func(t *testing.T) {
			p := newParticipationEnv(t)
			_, err := p.listParticipants().Execute(ctx, event.ListParticipantsInput{EventID: p.EventID, MemberID: testutil.Member1})
			if !errors.Is(err, domain.ErrNotAdmin) {
				t.Errorf("err = %v", err)
			}
		})

		t.Run("存在しないイベントは見つからない", func(t *testing.T) {
			p := newParticipationEnv(t)
			_, err := p.listParticipants().Execute(ctx, event.ListParticipantsInput{EventID: "none", MemberID: testutil.Admin})
			if !errors.Is(err, domain.ErrNotFound) {
				t.Errorf("err = %v", err)
			}
		})
	})
}

func TestDecideParticipants(t *testing.T) {
	ctx := context.Background()
	decide := func(p *participationEnv, who string, status entity.ParticipationStatus, users ...string) error {
		return p.decide().Execute(ctx, event.DecideParticipantsInput{EventID: p.EventID, MemberID: who, UserIDs: users, Status: status})
	}

	t.Run("正常系", func(t *testing.T) {
		t.Run("管理者は、1 人を参加可にできる(ほかの人は変わらない)", func(t *testing.T) {
			p := newParticipationEnv(t)
			p.appliedBy(t)
			if err := decide(p, testutil.Admin, entity.StatusConfirmed, testutil.Member1); err != nil {
				t.Fatal(err)
			}
			if p.statusOf(t, testutil.Member1) != entity.StatusConfirmed || p.statusOf(t, "member-2") != entity.StatusApplied {
				t.Error("member-1 だけが参加可になるはず")
			}
		})

		t.Run("管理者は、複数人を一度に見送りにできる", func(t *testing.T) {
			p := newParticipationEnv(t)
			p.appliedBy(t)
			if err := decide(p, testutil.Admin, entity.StatusRejected, testutil.Member1, "member-2"); err != nil {
				t.Fatal(err)
			}
			if p.statusOf(t, testutil.Member1) != entity.StatusRejected || p.statusOf(t, "member-2") != entity.StatusRejected {
				t.Error("2 人とも見送りになるはず")
			}
		})

		t.Run("決めた後でも、別の結果に変えられる", func(t *testing.T) {
			p := newParticipationEnv(t)
			p.appliedBy(t)
			_ = decide(p, testutil.Admin, entity.StatusRejected, testutil.Member1)
			if err := decide(p, testutil.Admin, entity.StatusConfirmed, testutil.Member1); err != nil {
				t.Fatal(err)
			}
			if p.statusOf(t, testutil.Member1) != entity.StatusConfirmed {
				t.Error("参加可に変わるはず")
			}
		})

		t.Run("同じ人を重ねて指定しても、1 人として扱う", func(t *testing.T) {
			p := newParticipationEnv(t)
			p.appliedBy(t)
			if err := decide(p, testutil.Admin, entity.StatusConfirmed, testutil.Member1, testutil.Member1); err != nil {
				t.Fatal(err)
			}
		})

		t.Run("参加可にした人には、参加者限定の内容が見えるようになる", func(t *testing.T) {
			p := newParticipationEnv(t)
			p.appliedBy(t)
			_ = decide(p, testutil.Admin, entity.StatusConfirmed, testutil.Member1)
			v, err := p.get().Execute(ctx, event.GetInput{EventID: p.EventID, MemberID: testutil.Member1})
			if err != nil || v.State != event.StateConfirmed || v.Participant == nil {
				t.Errorf("参加者限定の内容が見えるはず: %+v, %v", v, err)
			}
		})

		t.Run("更新日時が、決めた時刻になる", func(t *testing.T) {
			p := newParticipationEnv(t)
			p.appliedBy(t)
			p.Clock.T = p.Clock.T.AddDate(0, 0, 1)
			_ = decide(p, testutil.Admin, entity.StatusConfirmed, testutil.Member1)
			got, _ := p.Participations.Find(ctx, p.EventID, testutil.Member1)
			if !got.UpdatedAt.Equal(p.Clock.T) || got.CreatedAt.Equal(p.Clock.T) {
				t.Errorf("UpdatedAt だけが変わるはず: %+v", got)
			}
		})
	})

	t.Run("異常系", func(t *testing.T) {
		t.Run("管理者以外は、決められない(自分自身も)", func(t *testing.T) {
			p := newParticipationEnv(t)
			p.appliedBy(t)
			err := decide(p, testutil.Member1, entity.StatusConfirmed, testutil.Member1)
			if !errors.Is(err, domain.ErrNotAdmin) || p.statusOf(t, testutil.Member1) != entity.StatusApplied {
				t.Errorf("err = %v", err)
			}
		})

		t.Run("参加可と見送り以外の状態には、変えられない", func(t *testing.T) {
			p := newParticipationEnv(t)
			p.appliedBy(t)
			err := decide(p, testutil.Admin, entity.StatusApplied, testutil.Member1)
			if !errors.Is(err, domain.ErrInvalidStatus) {
				t.Errorf("err = %v", err)
			}
		})

		t.Run("対象が 1 人もいなければ、エラーにする", func(t *testing.T) {
			p := newParticipationEnv(t)
			err := decide(p, testutil.Admin, entity.StatusConfirmed)
			if !errors.Is(err, domain.ErrNoTargets) {
				t.Errorf("err = %v", err)
			}
		})

		t.Run("一括の中に、申し込んでいない人が 1 人でもいれば、誰も変えない", func(t *testing.T) {
			p := newParticipationEnv(t)
			p.appliedBy(t)
			err := decide(p, testutil.Admin, entity.StatusConfirmed, testutil.Member1, "not-applied")
			if !errors.Is(err, domain.ErrNotFound) {
				t.Errorf("err = %v", err)
			}
			if p.statusOf(t, testutil.Member1) != entity.StatusApplied {
				t.Error("member-1 も変わってはいけない")
			}
		})

		t.Run("存在しないイベントは見つからない", func(t *testing.T) {
			p := newParticipationEnv(t)
			err := p.decide().Execute(ctx, event.DecideParticipantsInput{EventID: "none", MemberID: testutil.Admin, UserIDs: []string{"x"}, Status: entity.StatusConfirmed})
			if !errors.Is(err, domain.ErrNotFound) {
				t.Errorf("err = %v", err)
			}
		})
	})
}
