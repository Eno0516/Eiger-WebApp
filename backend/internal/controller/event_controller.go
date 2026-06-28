package controller

import (
	"context"
	"errors"

	"github.com/google/uuid"

	"github.com/enoro/eiger-webapp/backend/gen"
	"github.com/enoro/eiger-webapp/backend/internal/domain/entity"
	domainrepo "github.com/enoro/eiger-webapp/backend/internal/domain/repository"
	"github.com/enoro/eiger-webapp/backend/internal/handler/http/middleware"
	eventuc "github.com/enoro/eiger-webapp/backend/internal/usecase/event"
	"github.com/enoro/eiger-webapp/backend/pkg/apperrors"
)

type EventController struct {
	eventRepo                 domainrepo.EventRepository
	participantRepo           domainrepo.EventParticipantRepository
	createEventUC             *eventuc.CreateEventUseCase
	listEventsUC              *eventuc.ListEventsUseCase
	applyEventUC              *eventuc.ApplyEventUseCase
	updateParticipantStatusUC *eventuc.UpdateParticipantStatusUseCase
	bulkUpdateParticipantsUC  *eventuc.BulkUpdateParticipantsUseCase
	confirmEventUC            *eventuc.ConfirmEventUseCase
}

func NewEventController(
	eventRepo domainrepo.EventRepository,
	participantRepo domainrepo.EventParticipantRepository,
	createEventUC *eventuc.CreateEventUseCase,
	listEventsUC *eventuc.ListEventsUseCase,
	applyEventUC *eventuc.ApplyEventUseCase,
	updateParticipantStatusUC *eventuc.UpdateParticipantStatusUseCase,
	bulkUpdateParticipantsUC *eventuc.BulkUpdateParticipantsUseCase,
	confirmEventUC *eventuc.ConfirmEventUseCase,
) *EventController {
	return &EventController{
		eventRepo:                 eventRepo,
		participantRepo:           participantRepo,
		createEventUC:             createEventUC,
		listEventsUC:              listEventsUC,
		applyEventUC:              applyEventUC,
		updateParticipantStatusUC: updateParticipantStatusUC,
		bulkUpdateParticipantsUC:  bulkUpdateParticipantsUC,
		confirmEventUC:            confirmEventUC,
	}
}

// eventToGen は entity.Event を gen.Event に変換する。
func eventToGen(e *entity.Event) gen.Event {
	return gen.Event{
		Id:           uuid.MustParse(e.ID),
		CircleId:     uuid.MustParse(e.CircleID),
		Title:        e.Title,
		Date:         e.Date,
		Description:  e.Description,
		FormId:       e.FormID,
		LiffUrl:      e.LiffURL,
		LineGroupUrl: e.LineGroupURL,
		ConfirmedAt:  e.ConfirmedAt,
		CreatedAt:    e.CreatedAt,
		UpdatedAt:    e.UpdatedAt,
	}
}

// eventParticipantToGen は entity.EventParticipant を gen.EventParticipant に変換する。
func eventParticipantToGen(p *entity.EventParticipant) gen.EventParticipant {
	return gen.EventParticipant{
		EventId:   uuid.MustParse(p.EventID),
		UserId:    uuid.MustParse(p.UserID),
		Status:    gen.EventParticipantStatus(p.Status),
		CreatedAt: p.CreatedAt,
		UpdatedAt: p.UpdatedAt,
	}
}

// ListEvents GET /circles/{circleId}/events
func (c *EventController) ListEvents(ctx context.Context, req gen.ListEventsRequestObject) (gen.ListEventsResponseObject, error) {
	events, err := c.listEventsUC.Execute(ctx, eventuc.ListEventsInput{CircleID: req.CircleId.String()})
	if err != nil {
		return nil, err
	}
	res := make(gen.ListEvents200JSONResponse, len(events))
	for i, ev := range events {
		res[i] = eventToGen(ev)
	}
	return res, nil
}

// CreateEvent POST /circles/{circleId}/events
func (c *EventController) CreateEvent(ctx context.Context, req gen.CreateEventRequestObject) (gen.CreateEventResponseObject, error) {
	out, err := c.createEventUC.Execute(ctx, eventuc.CreateEventInput{
		CircleID:     req.CircleId.String(),
		Title:        req.Body.Title,
		Date:         req.Body.Date,
		Description:  req.Body.Description,
		FormID:       req.Body.FormId,
		LiffURL:      req.Body.LiffUrl,
		LineGroupURL: req.Body.LineGroupUrl,
	})
	if err != nil {
		return nil, err
	}
	return gen.CreateEvent201JSONResponse(eventToGen(out)), nil
}

// ApplyEvent POST /events/{id}/apply
func (c *EventController) ApplyEvent(ctx context.Context, req gen.ApplyEventRequestObject) (gen.ApplyEventResponseObject, error) {
	claims, ok := middleware.ClaimsFromContext(ctx)
	if !ok {
		return gen.ApplyEvent401JSONResponse{Error: "unauthorized"}, nil
	}
	if err := c.applyEventUC.Execute(ctx, eventuc.ApplyEventInput{
		EventID: req.Id.String(),
		UserID:  claims.UserID,
	}); err != nil {
		return nil, err
	}
	return gen.ApplyEvent204Response{}, nil
}

// ConfirmEvent POST /events/{id}/confirm
func (c *EventController) ConfirmEvent(ctx context.Context, req gen.ConfirmEventRequestObject) (gen.ConfirmEventResponseObject, error) {
	if err := c.confirmEventUC.Execute(ctx, eventuc.ConfirmEventInput{EventID: req.Id.String()}); err != nil {
		return nil, err
	}
	return gen.ConfirmEvent204Response{}, nil
}

// BulkUpdateParticipants PUT /events/{id}/participants
func (c *EventController) BulkUpdateParticipants(ctx context.Context, req gen.BulkUpdateParticipantsRequestObject) (gen.BulkUpdateParticipantsResponseObject, error) {
	participants := make([]eventuc.BulkParticipantUpdate, len(req.Body.Participants))
	for i, p := range req.Body.Participants {
		participants[i] = eventuc.BulkParticipantUpdate{
			UserID: p.UserId.String(),
			Status: entity.ParticipantStatus(p.Status),
		}
	}
	if err := c.bulkUpdateParticipantsUC.Execute(ctx, eventuc.BulkUpdateParticipantsInput{
		EventID:     req.Id.String(),
		Participant: participants,
	}); err != nil {
		return nil, err
	}
	return gen.BulkUpdateParticipants204Response{}, nil
}

// UpdateParticipantStatus PATCH /events/{id}/participants/{userId}
func (c *EventController) UpdateParticipantStatus(ctx context.Context, req gen.UpdateParticipantStatusRequestObject) (gen.UpdateParticipantStatusResponseObject, error) {
	if err := c.updateParticipantStatusUC.Execute(ctx, eventuc.UpdateParticipantStatusInput{
		EventID: req.Id.String(),
		UserID:  req.UserId.String(),
		Status:  entity.ParticipantStatus(req.Body.Status),
	}); err != nil {
		return nil, err
	}
	return gen.UpdateParticipantStatus204Response{}, nil
}

// ListEventParticipants GET /events/{id}/participants
func (c *EventController) ListEventParticipants(ctx context.Context, req gen.ListEventParticipantsRequestObject) (gen.ListEventParticipantsResponseObject, error) {
	if _, err := c.eventRepo.FindByID(ctx, req.Id.String()); err != nil {
		return nil, err
	}
	participants, err := c.participantRepo.FindByEvent(ctx, req.Id.String())
	if err != nil {
		return nil, err
	}
	res := make(gen.ListEventParticipants200JSONResponse, len(participants))
	for i, p := range participants {
		res[i] = eventParticipantToGen(p)
	}
	return res, nil
}

// GetMyEventParticipation GET /events/{id}/my-status
func (c *EventController) GetMyEventParticipation(ctx context.Context, req gen.GetMyEventParticipationRequestObject) (gen.GetMyEventParticipationResponseObject, error) {
	if _, err := c.eventRepo.FindByID(ctx, req.Id.String()); err != nil {
		return nil, err
	}
	claims, ok := middleware.ClaimsFromContext(ctx)
	if !ok {
		return gen.GetMyEventParticipation401JSONResponse{Error: "unauthorized"}, nil
	}
	p, err := c.participantRepo.FindByEventAndUser(ctx, req.Id.String(), claims.UserID)
	if err != nil {
		if errors.Is(err, apperrors.ErrNotFound) {
			return gen.GetMyEventParticipation200JSONResponse{Status: gen.MyEventParticipationStatusNone}, nil
		}
		return nil, err
	}
	return gen.GetMyEventParticipation200JSONResponse{Status: gen.MyEventParticipationStatus(p.Status)}, nil
}

// ListConfirmedMembers GET /events/{id}/confirmed-members
func (c *EventController) ListConfirmedMembers(ctx context.Context, req gen.ListConfirmedMembersRequestObject) (gen.ListConfirmedMembersResponseObject, error) {
	if _, err := c.eventRepo.FindByID(ctx, req.Id.String()); err != nil {
		return nil, err
	}
	participants, err := c.participantRepo.FindConfirmedByEvent(ctx, req.Id.String())
	if err != nil {
		return nil, err
	}
	res := make(gen.ListConfirmedMembers200JSONResponse, len(participants))
	for i, p := range participants {
		res[i] = gen.ConfirmedMember{UserId: uuid.MustParse(p.UserID)}
	}
	return res, nil
}
