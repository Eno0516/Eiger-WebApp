package miniapp

import (
	"context"

	"github.com/rs/zerolog"

	car "github.com/enoro/eiger-webapp/miniapps/car/backend"
	event "github.com/enoro/eiger-webapp/miniapps/event/backend"

	domainrepo "github.com/enoro/eiger-webapp/backend/internal/domain/repository"
	"github.com/enoro/eiger-webapp/backend/pkg/linemsg"
)

// Pusher は、LINE にメッセージを送る(linemsg.Client が満たす)。
type Pusher interface {
	Push(ctx context.Context, to string, messages ...linemsg.Message) error
}

// lineMessenger は、ミニアプリが作った文面を、メンバーの LINE に push で届ける。文面には関与しない。
// 通知は付随的なものなので、宛先が引けない・送れないときはログに残すだけで、呼び出し元の処理は成功のままにする。
type lineMessenger struct {
	users  domainrepo.UserRepository
	pusher Pusher
	log    zerolog.Logger
}

var (
	_ car.Messenger   = lineMessenger{}
	_ event.Messenger = lineMessenger{}
)

func (m lineMessenger) Send(ctx context.Context, memberID, text string) {
	recipient, err := m.users.FindByID(ctx, memberID)
	if err != nil || recipient.LineUserID == "" {
		m.log.Warn().Err(err).Msg("miniapp message: recipient line id not found")
		return
	}
	if err := m.pusher.Push(ctx, recipient.LineUserID, linemsg.Text(text)); err != nil {
		m.log.Warn().Err(err).Msg("miniapp message: push failed")
	}
}
