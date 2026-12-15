package miniapp

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/rs/zerolog"

	car "github.com/enoro/eiger-webapp/miniapps/car/backend"

	"github.com/enoro/eiger-webapp/backend/internal/domain/entity"
	memrepo "github.com/enoro/eiger-webapp/backend/internal/repository/memory"
	"github.com/enoro/eiger-webapp/backend/pkg/linemsg"
)

type fakePusher struct {
	to   []string
	text []string
	err  error
}

func (p *fakePusher) Push(_ context.Context, to string, msgs ...linemsg.Message) error {
	p.to = append(p.to, to)
	for _, m := range msgs {
		p.text = append(p.text, m["text"].(string))
	}
	return p.err
}

// newAdjacent は、u1(先に借りる人。LINE は Uline1)と u2(はなこ・B2)がいる状態を作り、u1・u2 の ID を返す。
func newAdjacent(t *testing.T) (n adjacentNotifier, p *fakePusher, u1, u2 string) {
	t.Helper()
	ctx := context.Background()
	users, profiles := memrepo.NewUserRepository(), memrepo.NewUserProfileRepository()
	a, err := users.Create(ctx, &entity.User{LineUserID: "Uline1"})
	if err != nil {
		t.Fatal(err)
	}
	b, err := users.Create(ctx, &entity.User{LineUserID: "Uline2"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := profiles.Create(ctx, &entity.UserProfile{UserID: b.ID, DisplayName: "はなこ", Grade: entity.GradeB2}); err != nil {
		t.Fatal(err)
	}
	p = &fakePusher{}
	return adjacentNotifier{users: users, profiles: profiles, pusher: p, log: zerolog.Nop()}, p, a.ID, b.ID
}

func TestAdjacentNotifier(t *testing.T) {
	ctx := context.Background()
	start := time.Date(2026, 12, 1, 5, 0, 0, 0, time.UTC) // JST 14:00
	base := car.AdjacentNotice{CarName: "サークルカー", OtherIsNext: true, OtherStart: start, OtherEnd: start.Add(2 * time.Hour)}

	t.Run("先に借りる人の LINE に、次の予約者の名前・学年・時間を送る", func(t *testing.T) {
		n, p, u1, u2 := newAdjacent(t)
		notice := base
		notice.RecipientID, notice.OtherID = u1, u2
		n.NotifyAdjacent(ctx, notice)
		if len(p.to) != 1 || p.to[0] != "Uline1" {
			t.Fatalf("u1 の LINE に送るはず: %v", p.to)
		}
		for _, want := range []string{"次に借りる人が3時間以内に存在します", "返却時間と場所にご注意", "次回予約者 : はなこ B2", "12/1 14:00"} {
			if !strings.Contains(p.text[0], want) {
				t.Errorf("本文に %q が必要: %s", want, p.text[0])
			}
		}
	})

	t.Run("後に借りる人には、直前の予約者として伝える", func(t *testing.T) {
		n, p, u1, u2 := newAdjacent(t)
		notice := base
		notice.RecipientID, notice.OtherID = u1, u2
		notice.OtherIsNext = false
		n.NotifyAdjacent(ctx, notice)
		if !strings.Contains(p.text[0], "直前の予約者 : はなこ B2") {
			t.Errorf("直前の予約者が出るはず: %s", p.text[0])
		}
	})

	t.Run("宛先の LINE が引けないときは、何も送らない", func(t *testing.T) {
		n, p, u1, u2 := newAdjacent(t)
		notice := base
		notice.RecipientID, notice.OtherID = u1, u2
		notice.RecipientID = "nobody"
		n.NotifyAdjacent(ctx, notice)
		if len(p.to) != 0 {
			t.Errorf("送られないはず: %v", p.to)
		}
	})

	t.Run("送信に失敗しても、パニックやエラーにしない", func(t *testing.T) {
		n, p, u1, u2 := newAdjacent(t)
		notice := base
		notice.RecipientID, notice.OtherID = u1, u2
		p.err = errors.New("boom")
		n.NotifyAdjacent(ctx, notice)
	})
}
