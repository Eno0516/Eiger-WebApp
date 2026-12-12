package controller

import (
	"context"

	"github.com/google/uuid"

	"github.com/enoro/eiger-webapp/backend/gen"
	"github.com/enoro/eiger-webapp/backend/internal/domain/entity"
	"github.com/enoro/eiger-webapp/backend/internal/handler/http/middleware"
	authuc "github.com/enoro/eiger-webapp/backend/internal/usecase/auth"
	circleuc "github.com/enoro/eiger-webapp/backend/internal/usecase/circle"
)

type CircleController struct {
	listCirclesUC      *circleuc.ListCirclesUseCase
	listMyCirclesUC    *circleuc.ListMyCirclesUseCase
	createCircleUC     *circleuc.CreateCircleUseCase
	deleteCircleUC     *circleuc.DeleteCircleUseCase
	applyCircleUC      *circleuc.ApplyCircleUseCase
	getCircleMembersUC *circleuc.GetCircleMembersUseCase
	approveMemberUC    *circleuc.ApproveMemberUseCase
	updateMemberRoleUC *authuc.UpdateCircleMemberRoleUseCase
}

func NewCircleController(
	listCirclesUC *circleuc.ListCirclesUseCase,
	listMyCirclesUC *circleuc.ListMyCirclesUseCase,
	createCircleUC *circleuc.CreateCircleUseCase,
	deleteCircleUC *circleuc.DeleteCircleUseCase,
	applyCircleUC *circleuc.ApplyCircleUseCase,
	getCircleMembersUC *circleuc.GetCircleMembersUseCase,
	approveMemberUC *circleuc.ApproveMemberUseCase,
	updateMemberRoleUC *authuc.UpdateCircleMemberRoleUseCase,
) *CircleController {
	return &CircleController{
		listCirclesUC:      listCirclesUC,
		listMyCirclesUC:    listMyCirclesUC,
		createCircleUC:     createCircleUC,
		deleteCircleUC:     deleteCircleUC,
		applyCircleUC:      applyCircleUC,
		getCircleMembersUC: getCircleMembersUC,
		approveMemberUC:    approveMemberUC,
		updateMemberRoleUC: updateMemberRoleUC,
	}
}

// circleToGen は entity.Circle を gen.Circle に変換する。
func circleToGen(c *entity.Circle) gen.Circle {
	return gen.Circle{
		Id:                 uuid.MustParse(c.ID),
		Name:               c.Name,
		Description:        c.Description,
		ApplicationFormUrl: c.ApplicationFormURL,
		SpreadsheetId:      c.SpreadsheetID,
		CreatedAt:          c.CreatedAt,
		UpdatedAt:          c.UpdatedAt,
	}
}

// circleMemberToGen は entity.CircleMember を gen.CircleMember に変換する。
func circleMemberToGen(m *entity.CircleMember) gen.CircleMember {
	return gen.CircleMember{
		CircleId: uuid.MustParse(m.CircleID),
		UserId:   uuid.MustParse(m.UserID),
		Role:     gen.CircleMemberRole(m.Role),
		JoinedAt: m.JoinedAt,
	}
}

// ListCircles GET /circles
func (c *CircleController) ListCircles(ctx context.Context, req gen.ListCirclesRequestObject) (gen.ListCirclesResponseObject, error) {
	claims, ok := middleware.ClaimsFromContext(ctx)
	if !ok {
		return gen.ListCircles401JSONResponse{Error: "unauthorized"}, nil
	}
	circles, err := c.listCirclesUC.Execute(ctx, circleuc.ListCirclesInput{IsSystemAdmin: claims.IsSystemAdmin})
	if err != nil {
		return nil, err
	}
	res := make(gen.ListCircles200JSONResponse, len(circles))
	for i, circle := range circles {
		res[i] = circleToGen(circle)
	}
	return res, nil
}

// ListMyCircles GET /me/circles
// 自分が関わっているサークルと、その立場（visitor = 申請中 / member / admin）を返す。
func (c *CircleController) ListMyCircles(ctx context.Context, req gen.ListMyCirclesRequestObject) (gen.ListMyCirclesResponseObject, error) {
	claims, ok := middleware.ClaimsFromContext(ctx)
	if !ok {
		return gen.ListMyCircles401JSONResponse{Error: "unauthorized"}, nil
	}
	members, err := c.listMyCirclesUC.Execute(ctx, circleuc.ListMyCirclesInput{UserID: claims.UserID})
	if err != nil {
		return nil, err
	}
	res := make(gen.ListMyCircles200JSONResponse, len(members))
	for i, m := range members {
		res[i] = gen.MyCircleMembership{CircleId: uuid.MustParse(m.CircleID), Role: string(m.Role)}
	}
	return res, nil
}

// CreateCircle POST /circles
func (c *CircleController) CreateCircle(ctx context.Context, req gen.CreateCircleRequestObject) (gen.CreateCircleResponseObject, error) {
	out, err := c.createCircleUC.Execute(ctx, circleuc.CreateCircleInput{
		Name:               req.Body.Name,
		Description:        req.Body.Description,
		ApplicationFormURL: req.Body.ApplicationFormUrl,
		SpreadsheetID:      req.Body.SpreadsheetId,
	})
	if err != nil {
		return nil, err
	}
	return gen.CreateCircle201JSONResponse(circleToGen(out)), nil
}

// DeleteCircle DELETE /circles/{id}
func (c *CircleController) DeleteCircle(ctx context.Context, req gen.DeleteCircleRequestObject) (gen.DeleteCircleResponseObject, error) {
	if err := c.deleteCircleUC.Execute(ctx, circleuc.DeleteCircleInput{CircleID: req.Id.String()}); err != nil {
		return nil, err
	}
	return gen.DeleteCircle204Response{}, nil
}

// ApplyCircle POST /circles/{id}/apply
func (c *CircleController) ApplyCircle(ctx context.Context, req gen.ApplyCircleRequestObject) (gen.ApplyCircleResponseObject, error) {
	claims, ok := middleware.ClaimsFromContext(ctx)
	if !ok {
		return gen.ApplyCircle401JSONResponse{Error: "unauthorized"}, nil
	}
	if err := c.applyCircleUC.Execute(ctx, circleuc.ApplyCircleInput{
		CircleID: req.Id.String(),
		UserID:   claims.UserID,
	}); err != nil {
		return nil, err
	}
	return gen.ApplyCircle204Response{}, nil
}

// GetCircleMembers GET /circles/{id}/members
func (c *CircleController) GetCircleMembers(ctx context.Context, req gen.GetCircleMembersRequestObject) (gen.GetCircleMembersResponseObject, error) {
	members, err := c.getCircleMembersUC.Execute(ctx, circleuc.GetCircleMembersInput{CircleID: req.Id.String()})
	if err != nil {
		return nil, err
	}
	res := make(gen.GetCircleMembers200JSONResponse, len(members))
	for i, m := range members {
		res[i] = circleMemberToGen(m)
	}
	return res, nil
}

// ApproveMember POST /circles/{id}/members/{userId}/approve
func (c *CircleController) ApproveMember(ctx context.Context, req gen.ApproveMemberRequestObject) (gen.ApproveMemberResponseObject, error) {
	if err := c.approveMemberUC.Execute(ctx, circleuc.ApproveMemberInput{
		CircleID:     req.Id.String(),
		TargetUserID: req.UserId.String(),
	}); err != nil {
		return nil, err
	}
	return gen.ApproveMember204Response{}, nil
}

// UpdateCircleMemberRole PATCH /circles/{id}/members/{userId}/role
func (c *CircleController) UpdateCircleMemberRole(ctx context.Context, req gen.UpdateCircleMemberRoleRequestObject) (gen.UpdateCircleMemberRoleResponseObject, error) {
	if err := c.updateMemberRoleUC.Execute(ctx, authuc.UpdateCircleMemberRoleInput{
		CircleID:     req.Id.String(),
		TargetUserID: req.UserId.String(),
		NewRole:      entity.CircleRole(req.Body.Role),
	}); err != nil {
		return nil, err
	}
	return gen.UpdateCircleMemberRole200JSONResponse{Message: "role updated"}, nil
}
