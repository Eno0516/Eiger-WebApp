package miniapp

import (
	"context"
	"errors"
	"testing"

	"github.com/rs/zerolog"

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

// newMessenger は、u1(LINE は Uline1)がいる状態を作り、u1 の ID を返す。
func newMessenger(t *testing.T) (m lineMessenger, p *fakePusher, u1 string) {
	t.Helper()
	users := memrepo.NewUserRepository()
	a, err := users.Create(context.Background(), &entity.User{LineUserID: "Uline1"})
	if err != nil {
		t.Fatal(err)
	}
	p = &fakePusher{}
	return lineMessenger{users: users, pusher: p, log: zerolog.Nop()}, p, a.ID
}

func TestLineMessenger(t *testing.T) {
	ctx := context.Background()

	t.Run("渡された文面を、そのまま宛先の LINE に送る", func(t *testing.T) {
		m, p, u1 := newMessenger(t)
		m.Send(ctx, u1, "こんにちは")
		if len(p.to) != 1 || p.to[0] != "Uline1" || p.text[0] != "こんにちは" {
			t.Errorf("Uline1 に文面そのままが送られるはず: %v %v", p.to, p.text)
		}
	})

	t.Run("宛先の LINE が引けないときは、何も送らない", func(t *testing.T) {
		m, p, _ := newMessenger(t)
		m.Send(ctx, "nobody", "こんにちは")
		if len(p.to) != 0 {
			t.Errorf("送られないはず: %v", p.to)
		}
	})

	t.Run("送信に失敗しても、パニックやエラーにしない", func(t *testing.T) {
		m, p, u1 := newMessenger(t)
		p.err = errors.New("boom")
		m.Send(ctx, u1, "こんにちは")
	})
}
