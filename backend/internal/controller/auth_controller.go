package controller

import (
	"context"
	"time"

	"github.com/rs/zerolog"

	"github.com/enoro/eiger-webapp/backend/gen"
	"github.com/enoro/eiger-webapp/backend/internal/domain/entity"
	"github.com/enoro/eiger-webapp/backend/internal/handler/http/middleware"
	authuc "github.com/enoro/eiger-webapp/backend/internal/usecase/auth"
	useruc "github.com/enoro/eiger-webapp/backend/internal/usecase/user"
	"github.com/enoro/eiger-webapp/backend/pkg/apperrors"
)

type AuthController struct {
	lineVerifyUC  *authuc.LineVerifyUseCase
	getOrCreateUC *useruc.GetOrCreateUserUseCase
	issueTokenUC  *authuc.IssueTokenUseCase
	registerUC    *authuc.RegisterUseCase
	logoutUC      *authuc.LogoutUseCase
	log           zerolog.Logger
}

func NewAuthController(
	lineVerifyUC *authuc.LineVerifyUseCase,
	getOrCreateUC *useruc.GetOrCreateUserUseCase,
	issueTokenUC *authuc.IssueTokenUseCase,
	registerUC *authuc.RegisterUseCase,
	logoutUC *authuc.LogoutUseCase,
	log zerolog.Logger,
) *AuthController {
	return &AuthController{
		lineVerifyUC:  lineVerifyUC,
		getOrCreateUC: getOrCreateUC,
		issueTokenUC:  issueTokenUC,
		registerUC:    registerUC,
		logoutUC:      logoutUC,
		log:           log,
	}
}

// LineAuth POST /auth/line
func (c *AuthController) LineAuth(ctx context.Context, req gen.LineAuthRequestObject) (gen.LineAuthResponseObject, error) {
	verified, err := c.lineVerifyUC.Execute(ctx, authuc.LineVerifyInput{IDToken: req.Body.IdToken})
	if err != nil {
		return nil, err
	}

	userResult, err := c.getOrCreateUC.Execute(ctx, useruc.GetOrCreateUserInput{LineUserID: verified.LineUserID})
	if err != nil {
		return nil, err
	}

	tokenResult, err := c.issueTokenUC.Execute(ctx, authuc.IssueTokenInput{
		UserID:        userResult.User.ID,
		IsSystemAdmin: userResult.User.IsSystemAdmin,
	})
	if err != nil {
		return nil, err
	}

	return gen.LineAuth200JSONResponse{Token: tokenResult.Token, IsNewUser: userResult.IsNewUser}, nil
}

// Logout POST /auth/logout
func (c *AuthController) Logout(ctx context.Context, req gen.LogoutRequestObject) (gen.LogoutResponseObject, error) {
	claims, ok := middleware.ClaimsFromContext(ctx)
	if !ok {
		return nil, apperrors.Unauthorized(apperrors.CodeUnauthorized, nil)
	}
	ttl := time.Until(claims.ExpiresAt.Time)
	if err := c.logoutUC.Execute(ctx, authuc.LogoutInput{JTI: claims.ID, TTL: ttl}); err != nil {
		c.log.Error().Err(err).Msg("logout failed")
		return nil, apperrors.Internal("logout failed", err)
	}
	return gen.Logout200JSONResponse{Message: "logged out"}, nil
}

// Signup POST /auth/signup
func (c *AuthController) Signup(ctx context.Context, req gen.SignupRequestObject) (gen.SignupResponseObject, error) {
	claims, ok := middleware.ClaimsFromContext(ctx)
	if !ok {
		return gen.Signup401JSONResponse{Error: "unauthorized"}, nil
	}
	out, err := c.registerUC.Execute(ctx, authuc.RegisterInput{
		UserID:      claims.UserID,
		DisplayName: req.Body.DisplayName,
		University:  req.Body.University,
		Faculty:     req.Body.Faculty,
		Grade:       entity.Grade(req.Body.Grade),
	})
	if err != nil {
		return nil, err
	}
	return gen.Signup201JSONResponse{DisplayName: out.Profile.DisplayName}, nil
}
