package miniapp

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/rs/zerolog"

	car "github.com/enoro/eiger-webapp/miniapps/car/backend"

	domainrepo "github.com/enoro/eiger-webapp/backend/internal/domain/repository"
	"github.com/enoro/eiger-webapp/backend/pkg/linemsg"
)

// Pusher は、LINE にメッセージを送る(linemsg.Client が満たす)。
type Pusher interface {
	Push(ctx context.Context, to string, messages ...linemsg.Message) error
}

// adjacentNotifier は、車の「前後に予約がある」通知を、LINE の push で届ける。
// 通知は付随的なものなので、宛先が引けない・送れないときはログに残すだけで、予約は成功のままにする。
type adjacentNotifier struct {
	users    domainrepo.UserRepository
	profiles domainrepo.UserProfileRepository
	pusher   Pusher
	log      zerolog.Logger
}

var _ car.AdjacentNotifier = adjacentNotifier{}

var jst = time.FixedZone("JST", 9*60*60)

func (n adjacentNotifier) NotifyAdjacent(ctx context.Context, notice car.AdjacentNotice) {
	recipient, err := n.users.FindByID(ctx, notice.RecipientID)
	if err != nil || recipient.LineUserID == "" {
		n.log.Warn().Err(err).Msg("car adjacent notify: recipient line id not found")
		return
	}
	var name, grade string
	if p, err := n.profiles.FindByUserID(ctx, notice.OtherID); err == nil {
		name, grade = p.DisplayName, string(p.Grade)
	}
	if err := n.pusher.Push(ctx, recipient.LineUserID, linemsg.Text(adjacentText(notice, name, grade))); err != nil {
		n.log.Warn().Err(err).Msg("car adjacent notify: push failed")
	}
}

// adjacentText は、通知の本文を作る。先に借りる人には「次の予約者」、後に借りる人には「直前の予約者」を伝える。
func adjacentText(notice car.AdjacentNotice, name, grade string) string {
	who := strings.TrimSpace(name + " " + grade)
	when := fmt.Sprintf("%s 〜 %s", notice.OtherStart.In(jst).Format("1/2 15:04"), notice.OtherEnd.In(jst).Format("1/2 15:04"))
	if notice.OtherIsNext {
		return fmt.Sprintf("【%s】次に借りる人が3時間以内に存在します。\n返却時間と場所にご注意のうえ超過しそうな場合には次の予約者に連絡を取って下さい。\n次回予約者 : %s\n次回の予約 : %s", notice.CarName, who, when)
	}
	return fmt.Sprintf("【%s】直前に借りる人が3時間以内に存在します。\n前の予約者の返却が遅れる場合があります。必要に応じて前の予約者に連絡を取って下さい。\n直前の予約者 : %s\n直前の予約 : %s", notice.CarName, who, when)
}
