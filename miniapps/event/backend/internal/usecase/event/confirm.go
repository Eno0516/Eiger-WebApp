package event

import (
	"context"

	"github.com/enoro/eiger-webapp/miniapps/event/backend/internal/domain/repository"
	"github.com/enoro/eiger-webapp/miniapps/event/backend/internal/usecase/membership"
	"github.com/enoro/eiger-webapp/miniapps/event/backend/internal/usecase/port"
)

type ConfirmInput struct {
	EventID  string
	MemberID string
}

type ConfirmUseCase struct {
	events  repository.EventRepository
	members membership.Directory
	clock   port.Clock
}

func NewConfirm(events repository.EventRepository, members membership.Directory, clock port.Clock) *ConfirmUseCase {
	return &ConfirmUseCase{events: events, members: members, clock: clock}
}

// Execute は、イベントを確定する。確定できるのは、そのイベントのサークルの管理者のみで、確定は 1 回だけ(取り消せない)。
// 確定後は、申込・回答の変更・参加者の更新・質問の変更ができない。
// 二重に確定しようとしたときは、ErrEventConfirmed(確認と更新は repository が不可分に行う)。
func (uc *ConfirmUseCase) Execute(ctx context.Context, in ConfirmInput) error {
	e, err := uc.events.FindByID(ctx, in.EventID)
	if err != nil {
		return err
	}
	if err := membership.RequireAdmin(ctx, uc.members, e.CircleID, in.MemberID); err != nil {
		return err
	}
	return uc.events.Confirm(ctx, e.ID, uc.clock.Now())
}
