package event_test

import (
	"context"
	"strings"
	"testing"

	"github.com/enoro/eiger-webapp/miniapps/event/backend/internal/domain/entity"
	"github.com/enoro/eiger-webapp/miniapps/event/backend/internal/testutil"
	"github.com/enoro/eiger-webapp/miniapps/event/backend/internal/usecase/event"
)

const lineURL = "https://line.me/ti/g/abc"

// withLineGroup は、イベントに LINE グループの URL を設定する。
func (p *participationEnv) withLineGroup(t *testing.T, url string) {
	t.Helper()
	e, err := p.Events.FindByID(context.Background(), p.EventID)
	if err != nil {
		t.Fatal(err)
	}
	e.LineGroupURL = &url
	if err := p.Events.Save(context.Background(), e); err != nil {
		t.Fatal(err)
	}
}

func (p *participationEnv) decideAs(t *testing.T, status entity.ParticipationStatus, users ...string) {
	t.Helper()
	err := p.decide().Execute(context.Background(), event.DecideParticipantsInput{EventID: p.EventID, MemberID: testutil.Admin, UserIDs: users, Status: status})
	if err != nil {
		t.Fatal(err)
	}
}

func TestDecideParticipants_参加可の通知(t *testing.T) {
	t.Run("参加可になった本人に、LINE グループの URL が 1 回送られる", func(t *testing.T) {
		p := newParticipationEnv(t)
		p.appliedBy(t)
		p.withLineGroup(t, lineURL)
		p.decideAs(t, entity.StatusConfirmed, testutil.Member1)

		if len(p.Messenger.Sent) != 1 || p.Messenger.Sent[0].To != testutil.Member1 {
			t.Fatalf("member-1 に 1 通のはず: %+v", p.Messenger.Sent)
		}
		text := p.Messenger.Sent[0].Text
		if !strings.Contains(text, lineURL) || !strings.Contains(text, "新歓BBQ") {
			t.Errorf("イベント名と URL が入るはず: %q", text)
		}
	})

	t.Run("複数人を一度に参加可にすると、それぞれの本人に送られる", func(t *testing.T) {
		p := newParticipationEnv(t)
		p.appliedBy(t)
		p.withLineGroup(t, lineURL)
		p.decideAs(t, entity.StatusConfirmed, testutil.Member1, "member-2")

		if len(p.Messenger.Sent) != 2 || p.Messenger.Sent[0].To != testutil.Member1 || p.Messenger.Sent[1].To != "member-2" {
			t.Errorf("2 人に 1 通ずつのはず: %+v", p.Messenger.Sent)
		}
	})

	t.Run("すでに参加可の人を、もう一度参加可にしても、送り直さない", func(t *testing.T) {
		p := newParticipationEnv(t)
		p.appliedBy(t)
		p.withLineGroup(t, lineURL)
		p.decideAs(t, entity.StatusConfirmed, testutil.Member1)
		p.decideAs(t, entity.StatusConfirmed, testutil.Member1, "member-2")

		if len(p.Messenger.Sent) != 2 {
			t.Errorf("member-1 に 1 通、member-2 に 1 通のはず: %+v", p.Messenger.Sent)
		}
	})

	t.Run("見送りにしても、送らない", func(t *testing.T) {
		p := newParticipationEnv(t)
		p.appliedBy(t)
		p.withLineGroup(t, lineURL)
		p.decideAs(t, entity.StatusRejected, testutil.Member1)

		if len(p.Messenger.Sent) != 0 {
			t.Errorf("送らないはず: %+v", p.Messenger.Sent)
		}
	})

	t.Run("LINE グループの URL が未設定なら、送らない(参加可にはなる)", func(t *testing.T) {
		p := newParticipationEnv(t)
		p.appliedBy(t)
		p.decideAs(t, entity.StatusConfirmed, testutil.Member1)

		if len(p.Messenger.Sent) != 0 || p.statusOf(t, testutil.Member1) != entity.StatusConfirmed {
			t.Errorf("送らず、参加可になるはず: %+v", p.Messenger.Sent)
		}
	})

	t.Run("決定が失敗した(申込のない人が混ざった)ときは、誰にも送らない", func(t *testing.T) {
		p := newParticipationEnv(t)
		p.appliedBy(t)
		p.withLineGroup(t, lineURL)
		_ = p.decide().Execute(context.Background(), event.DecideParticipantsInput{
			EventID: p.EventID, MemberID: testutil.Admin, UserIDs: []string{testutil.Member1, "nobody"}, Status: entity.StatusConfirmed,
		})

		if len(p.Messenger.Sent) != 0 {
			t.Errorf("送らないはず: %+v", p.Messenger.Sent)
		}
	})

	t.Run("見送りから参加可に変えたときは、送られる", func(t *testing.T) {
		p := newParticipationEnv(t)
		p.appliedBy(t)
		p.withLineGroup(t, lineURL)
		p.decideAs(t, entity.StatusRejected, testutil.Member1)
		p.decideAs(t, entity.StatusConfirmed, testutil.Member1)

		if len(p.Messenger.Sent) != 1 {
			t.Errorf("1 通のはず: %+v", p.Messenger.Sent)
		}
	})
}
