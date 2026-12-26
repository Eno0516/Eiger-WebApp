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
	events    repository.EventRepository
	defaults  repository.DefaultQuestionRepository
	questions repository.EventQuestionRepository
	members   membership.Directory
	clock     port.Clock
	ids       port.IDGenerator
}

func NewCreate(events repository.EventRepository, defaults repository.DefaultQuestionRepository, questions repository.EventQuestionRepository, members membership.Directory, clock port.Clock, ids port.IDGenerator) *CreateUseCase {
	return &CreateUseCase{events: events, defaults: defaults, questions: questions, members: members, clock: clock, ids: ids}
}

// Execute は、イベントを作る。作れるのは、そのサークルの管理者のみ。
// サークルの標準の質問は、そのイベントの質問として、コピーされる(後から標準の質問を変えても、このイベントの質問は変わらない)。
func (uc *CreateUseCase) Execute(ctx context.Context, in CreateInput) (entity.Event, error) {
	if err := membership.RequireAdmin(ctx, uc.members, in.CircleID, in.MemberID); err != nil {
		return entity.Event{}, err
	}
	content, err := in.Content.Normalize()
	if err != nil {
		return entity.Event{}, err
	}
	defaults, err := uc.defaults.List(ctx, in.CircleID)
	if err != nil {
		return entity.Event{}, err
	}
	now := uc.clock.Now()
	e := entity.Event{ID: uc.ids.NewID(), CircleID: in.CircleID, Content: content, CreatedAt: now, UpdatedAt: now}
	if len(defaults) > 0 {
		// 質問を先に保存する。途中で失敗しても、質問だけが残る向きになり、「質問のないイベント」はできない。
		if err := uc.questions.Replace(ctx, e.ID, newQuestions(uc.ids, defaults)); err != nil {
			return entity.Event{}, err
		}
	}
	if err := uc.events.Save(ctx, e); err != nil {
		return entity.Event{}, err
	}
	return e, nil
}
