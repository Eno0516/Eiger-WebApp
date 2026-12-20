package event

import (
	"context"
	"time"

	"github.com/enoro/eiger-webapp/miniapps/event/backend/internal/domain/repository"
	"github.com/enoro/eiger-webapp/miniapps/event/backend/internal/usecase/membership"
)

// Summary は、一覧に出す項目。参加者だけに見せる案内と LINE グループ URL は、わざと含めない。
type Summary struct {
	ID          string
	Title       string
	Date        time.Time
	Description string
}

type ListInput struct {
	CircleID string
	MemberID string
}

type ListUseCase struct {
	events  repository.EventRepository
	members membership.Directory
}

func NewList(events repository.EventRepository, members membership.Directory) *ListUseCase {
	return &ListUseCase{events: events, members: members}
}

// Execute は、サークルのイベントの一覧を、日付の新しい順で返す。見られるのは、そのサークルのメンバーのみ。
func (uc *ListUseCase) Execute(ctx context.Context, in ListInput) ([]Summary, error) {
	if err := membership.RequireMember(ctx, uc.members, in.CircleID, in.MemberID); err != nil {
		return nil, err
	}
	events, err := uc.events.ListByCircle(ctx, in.CircleID)
	if err != nil {
		return nil, err
	}
	out := make([]Summary, 0, len(events))
	for _, e := range events {
		out = append(out, Summary{ID: e.ID, Title: e.Title, Date: e.Date, Description: e.Description})
	}
	return out, nil
}
