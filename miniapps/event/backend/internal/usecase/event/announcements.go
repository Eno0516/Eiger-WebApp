package event

import (
	"context"
	"time"

	"github.com/enoro/eiger-webapp/miniapps/event/backend/internal/domain"
	"github.com/enoro/eiger-webapp/miniapps/event/backend/internal/domain/entity"
	"github.com/enoro/eiger-webapp/miniapps/event/backend/internal/domain/repository"
	"github.com/enoro/eiger-webapp/miniapps/event/backend/internal/usecase/membership"
	"github.com/enoro/eiger-webapp/miniapps/event/backend/internal/usecase/port"
)

// requireFuture は、at が現在より後でなければ ErrPastSchedule を返す。
func requireFuture(clock port.Clock, at time.Time) error {
	if !at.After(clock.Now()) {
		return domain.ErrPastSchedule
	}
	return nil
}

// adminOfAnnouncement は、予約の持ち主のサークルの管理者であることを確かめる。
func adminOfAnnouncement(ctx context.Context, events repository.EventRepository, anns repository.AnnouncementRepository, members membership.Directory, id, memberID string) error {
	a, err := anns.FindByID(ctx, id)
	if err != nil {
		return err
	}
	e, err := events.FindByID(ctx, a.EventID)
	if err != nil {
		return err
	}
	return membership.RequireAdmin(ctx, members, e.CircleID, memberID)
}

type ScheduleAnnouncementInput struct {
	EventID     string
	MemberID    string
	ScheduledAt time.Time
}

type ScheduleAnnouncementUseCase struct {
	events  repository.EventRepository
	anns    repository.AnnouncementRepository
	groups  port.LineGroups
	members membership.Directory
	clock   port.Clock
	ids     port.IDGenerator
}

func NewScheduleAnnouncement(events repository.EventRepository, anns repository.AnnouncementRepository, groups port.LineGroups, members membership.Directory, clock port.Clock, ids port.IDGenerator) *ScheduleAnnouncementUseCase {
	return &ScheduleAnnouncementUseCase{events: events, anns: anns, groups: groups, members: members, clock: clock, ids: ids}
}

// Execute は、イベントの告知を、指定した日時にサークルの LINE グループへ送る予約を登録する。
// 登録できるのは、そのサークルの管理者のみ。過去(現在を含む)の日時と、LINE グループが未連携のサークルは登録できない。
func (uc *ScheduleAnnouncementUseCase) Execute(ctx context.Context, in ScheduleAnnouncementInput) (entity.Announcement, error) {
	e, err := uc.events.FindByID(ctx, in.EventID)
	if err != nil {
		return entity.Announcement{}, err
	}
	if err := membership.RequireAdmin(ctx, uc.members, e.CircleID, in.MemberID); err != nil {
		return entity.Announcement{}, err
	}
	if err := requireFuture(uc.clock, in.ScheduledAt); err != nil {
		return entity.Announcement{}, err
	}
	linked, err := uc.groups.IsLinked(ctx, e.CircleID)
	if err != nil {
		return entity.Announcement{}, err
	}
	if !linked {
		return entity.Announcement{}, domain.ErrGroupNotLinked
	}
	now := uc.clock.Now()
	a := entity.Announcement{
		ID: uc.ids.NewID(), EventID: e.ID, ScheduledAt: in.ScheduledAt,
		Status: entity.AnnouncementScheduled, CreatedAt: now, UpdatedAt: now,
	}
	if err := uc.anns.Create(ctx, a); err != nil {
		return entity.Announcement{}, err
	}
	return a, nil
}

type RescheduleAnnouncementInput struct {
	AnnouncementID string
	MemberID       string
	ScheduledAt    time.Time
}

type RescheduleAnnouncementUseCase struct {
	events  repository.EventRepository
	anns    repository.AnnouncementRepository
	members membership.Directory
	clock   port.Clock
}

func NewRescheduleAnnouncement(events repository.EventRepository, anns repository.AnnouncementRepository, members membership.Directory, clock port.Clock) *RescheduleAnnouncementUseCase {
	return &RescheduleAnnouncementUseCase{events: events, anns: anns, members: members, clock: clock}
}

// Execute は、送信待ちの予約の日時を変える。管理者のみ。過去の日時には変えられない。送信済み・取り消し済みは変えられない。
func (uc *RescheduleAnnouncementUseCase) Execute(ctx context.Context, in RescheduleAnnouncementInput) error {
	if err := adminOfAnnouncement(ctx, uc.events, uc.anns, uc.members, in.AnnouncementID, in.MemberID); err != nil {
		return err
	}
	if err := requireFuture(uc.clock, in.ScheduledAt); err != nil {
		return err
	}
	return uc.anns.Reschedule(ctx, in.AnnouncementID, in.ScheduledAt, uc.clock.Now())
}

type CancelAnnouncementInput struct {
	AnnouncementID string
	MemberID       string
}

type CancelAnnouncementUseCase struct {
	events  repository.EventRepository
	anns    repository.AnnouncementRepository
	members membership.Directory
	clock   port.Clock
}

func NewCancelAnnouncement(events repository.EventRepository, anns repository.AnnouncementRepository, members membership.Directory, clock port.Clock) *CancelAnnouncementUseCase {
	return &CancelAnnouncementUseCase{events: events, anns: anns, members: members, clock: clock}
}

// Execute は、送信待ちの予約を取り消す(記録は残る)。管理者のみ。送信済み・取り消し済みは取り消せない。
func (uc *CancelAnnouncementUseCase) Execute(ctx context.Context, in CancelAnnouncementInput) error {
	if err := adminOfAnnouncement(ctx, uc.events, uc.anns, uc.members, in.AnnouncementID, in.MemberID); err != nil {
		return err
	}
	return uc.anns.Cancel(ctx, in.AnnouncementID, uc.clock.Now())
}

type ListAnnouncementsInput struct {
	EventID  string
	MemberID string
}

// AnnouncementList は、イベントの予約の一覧と、サークルの LINE グループの連携状況。
type AnnouncementList struct {
	Items       []entity.Announcement
	GroupLinked bool
}

type ListAnnouncementsUseCase struct {
	events  repository.EventRepository
	anns    repository.AnnouncementRepository
	groups  port.LineGroups
	members membership.Directory
}

func NewListAnnouncements(events repository.EventRepository, anns repository.AnnouncementRepository, groups port.LineGroups, members membership.Directory) *ListAnnouncementsUseCase {
	return &ListAnnouncementsUseCase{events: events, anns: anns, groups: groups, members: members}
}

// Execute は、イベントの予約を、送信予定日時の早い順に返す(取り消し済みも含む)。管理者のみ。
func (uc *ListAnnouncementsUseCase) Execute(ctx context.Context, in ListAnnouncementsInput) (AnnouncementList, error) {
	e, err := uc.events.FindByID(ctx, in.EventID)
	if err != nil {
		return AnnouncementList{}, err
	}
	if err := membership.RequireAdmin(ctx, uc.members, e.CircleID, in.MemberID); err != nil {
		return AnnouncementList{}, err
	}
	items, err := uc.anns.ListByEvent(ctx, e.ID)
	if err != nil {
		return AnnouncementList{}, err
	}
	linked, err := uc.groups.IsLinked(ctx, e.CircleID)
	if err != nil {
		return AnnouncementList{}, err
	}
	return AnnouncementList{Items: items, GroupLinked: linked}, nil
}
