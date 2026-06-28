package controller

import (
	"context"

	"github.com/google/uuid"

	"github.com/enoro/eiger-webapp/backend/gen"
	"github.com/enoro/eiger-webapp/backend/internal/domain/entity"
	"github.com/enoro/eiger-webapp/backend/internal/handler/http/middleware"
	"github.com/enoro/eiger-webapp/backend/internal/usecase/user"
)

type UserController struct {
	getUC               *user.GetUserUseCase
	updateDisplayNameUC *user.UpdateDisplayNameUseCase
}

func NewUserController(getUC *user.GetUserUseCase, updateDisplayNameUC *user.UpdateDisplayNameUseCase) *UserController {
	return &UserController{getUC: getUC, updateDisplayNameUC: updateDisplayNameUC}
}

// GetUserById GET /users/{id}
func (c *UserController) GetUserById(ctx context.Context, req gen.GetUserByIdRequestObject) (gen.GetUserByIdResponseObject, error) {
	out, err := c.getUC.ExecuteByID(ctx, req.Id.String())
	if err != nil {
		return nil, err
	}
	return gen.GetUserById200JSONResponse(userToGen(out.User)), nil
}

// userToGen は entity.User を gen.User に変換する。
func userToGen(u *entity.User) gen.User {
	return gen.User{
		Id:            uuid.MustParse(u.ID),
		DisplayName:   u.DisplayName,
		IsRegistered:  u.IsRegistered,
		IsSystemAdmin: u.IsSystemAdmin,
		CreatedAt:     u.CreatedAt,
		UpdatedAt:     u.UpdatedAt,
	}
}

// ListUsers GET /users
func (c *UserController) ListUsers(ctx context.Context, req gen.ListUsersRequestObject) (gen.ListUsersResponseObject, error) {
	out, err := c.getUC.ExecuteAll(ctx)
	if err != nil {
		return nil, err
	}
	users := make(gen.ListUsers200JSONResponse, len(out.Users))
	for i, u := range out.Users {
		users[i] = userToGen(u)
	}
	return users, nil
}

// UpdateDisplayName PATCH /users/{id}/display-name
func (c *UserController) UpdateDisplayName(ctx context.Context, req gen.UpdateDisplayNameRequestObject) (gen.UpdateDisplayNameResponseObject, error) {
	claims, ok := middleware.ClaimsFromContext(ctx)
	if !ok {
		return gen.UpdateDisplayName401JSONResponse{Error: "unauthorized"}, nil
	}
	if !claims.IsSystemAdmin && claims.UserID != req.Id.String() {
		return gen.UpdateDisplayName403JSONResponse{Error: "forbidden"}, nil
	}
	if _, err := c.updateDisplayNameUC.Execute(ctx, user.UpdateDisplayNameInput{
		UserID:      req.Id.String(),
		DisplayName: req.Body.DisplayName,
	}); err != nil {
		return nil, err
	}
	updated, err := c.getUC.ExecuteByID(ctx, req.Id.String())
	if err != nil {
		return nil, err
	}
	return gen.UpdateDisplayName200JSONResponse(userToGen(updated.User)), nil
}
