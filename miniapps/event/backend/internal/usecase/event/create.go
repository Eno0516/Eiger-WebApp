// Package event は、イベントに関する usecase。
package event

import (
	"context"

	"github.com/enoro/eiger-webapp/miniapps/event/backend/internal/domain/entity"
	"github.com/enoro/eiger-webapp/miniapps/event/backend/internal/domain/repository"
	"github.com/enoro/eiger-webapp/miniapps/event/backend/internal/usecase/membership"
	"github.com/enoro/eiger-webapp/miniapps/event/backend/internal/usecase/port"
)

type CreateInput struct {
	CircleID string
	MemberID string
	entity.Content
}

type CreateUseCase struct {
	events  repository.EventRepository
	members membership.Directory
	clock   port.Clock
	ids     port.IDGenerator
}

func NewCreate(events repository.EventRepository, members membership.Directory, clock port.Clock, ids port.IDGenerator) *CreateUseCase {
	return &CreateUseCase{events: events, members: members, clock: clock, ids: ids}
}

// Execute は、イベントを作る。作れるのは、そのサークルの管理者のみ。
func (uc *CreateUseCase) Execute(ctx context.Context, in CreateInput) (entity.Event, error) {
	if err := membership.RequireAdmin(ctx, uc.members, in.CircleID, in.MemberID); err != nil {
		return entity.Event{}, err
	}
	content, err := in.Content.Normalize()
	if err != nil {
		return entity.Event{}, err
	}
	now := uc.clock.Now()
	e := entity.Event{ID: uc.ids.NewID(), CircleID: in.CircleID, Content: content, CreatedAt: now, UpdatedAt: now}
	if err := uc.events.Save(ctx, e); err != nil {
		return entity.Event{}, err
	}
	return e, nil
}
