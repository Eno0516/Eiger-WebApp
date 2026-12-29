// Package controller は gen.StrictServerInterface を実装する。
// HTTP の関心事（ステータスコード決定・JSON エンコード）は gen 層が担う。
// このパッケージは usecase を呼び出してビジネスロジックを実行するのみ。
package controller

import (
	"context"
	"encoding/json"
	"net/http"

	"github.com/rs/zerolog"

	"github.com/enoro/eiger-webapp/backend/gen"
	authuc "github.com/enoro/eiger-webapp/backend/internal/usecase/auth"
	useruc "github.com/enoro/eiger-webapp/backend/internal/usecase/user"
	"github.com/enoro/eiger-webapp/backend/pkg/apperrors"
)

// Server は StrictServerInterface の全メソッドを実装する。
// 各ドメインのメソッドは対応する *Controller に委譲する。
type Server struct {
	user   *UserController
	auth   *AuthController
	circle *CircleController
}

func NewServer(
	getUC *useruc.GetUserUseCase,
	updateDisplayNameUC *useruc.UpdateDisplayNameUseCase,
	lineVerifyUC *authuc.LineVerifyUseCase,
	getOrCreateUC *useruc.GetOrCreateUserUseCase,
	issueTokenUC *authuc.IssueTokenUseCase,
	registerUC *authuc.RegisterUseCase,
	logoutUC *authuc.LogoutUseCase,
	circle *CircleController,
	log zerolog.Logger,
) *Server {
	return &Server{
		user:   NewUserController(getUC, updateDisplayNameUC),
		auth:   NewAuthController(lineVerifyUC, getOrCreateUC, issueTokenUC, registerUC, logoutUC, log),
		circle: circle,
	}
}

// ResponseErrorHandler は usecase が返した error を apperrors を通じて
// ステータスコード・メッセージに変換し、{"error": "..."} 形式で返す。
// gen.NewStrictHandlerWithOptions の StrictHTTPServerOptions に渡す。
func ResponseErrorHandler(w http.ResponseWriter, r *http.Request, err error) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(apperrors.HTTPStatusCode(err))
	json.NewEncoder(w).Encode(gen.Error{Error: apperrors.HTTPMessage(err)})
}

// RequestErrorHandler はリクエスト自体の不正（JSONボディのデコード失敗・パスパラメータの
// 形式不正など）を 400 Bad Request として返す。
// gen.ServerInterfaceWrapper.ErrorHandlerFunc および
// gen.StrictHTTPServerOptions.RequestErrorHandlerFunc に渡す。
func RequestErrorHandler(w http.ResponseWriter, r *http.Request, err error) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusBadRequest)
	json.NewEncoder(w).Encode(gen.Error{Error: "invalid request"})
}

// --- auth ---

func (s *Server) LineAuth(ctx context.Context, req gen.LineAuthRequestObject) (gen.LineAuthResponseObject, error) {
	return s.auth.LineAuth(ctx, req)
}

func (s *Server) Logout(ctx context.Context, req gen.LogoutRequestObject) (gen.LogoutResponseObject, error) {
	return s.auth.Logout(ctx, req)
}

func (s *Server) Signup(ctx context.Context, req gen.SignupRequestObject) (gen.SignupResponseObject, error) {
	return s.auth.Signup(ctx, req)
}

// --- circles ---

func (s *Server) ListCircles(ctx context.Context, req gen.ListCirclesRequestObject) (gen.ListCirclesResponseObject, error) {
	return s.circle.ListCircles(ctx, req)
}

func (s *Server) ListMyCircles(ctx context.Context, req gen.ListMyCirclesRequestObject) (gen.ListMyCirclesResponseObject, error) {
	return s.circle.ListMyCircles(ctx, req)
}

func (s *Server) CreateCircle(ctx context.Context, req gen.CreateCircleRequestObject) (gen.CreateCircleResponseObject, error) {
	return s.circle.CreateCircle(ctx, req)
}

func (s *Server) DeleteCircle(ctx context.Context, req gen.DeleteCircleRequestObject) (gen.DeleteCircleResponseObject, error) {
	return s.circle.DeleteCircle(ctx, req)
}

func (s *Server) ApplyCircle(ctx context.Context, req gen.ApplyCircleRequestObject) (gen.ApplyCircleResponseObject, error) {
	return s.circle.ApplyCircle(ctx, req)
}

func (s *Server) GetCircleMembers(ctx context.Context, req gen.GetCircleMembersRequestObject) (gen.GetCircleMembersResponseObject, error) {
	return s.circle.GetCircleMembers(ctx, req)
}

func (s *Server) ApproveMember(ctx context.Context, req gen.ApproveMemberRequestObject) (gen.ApproveMemberResponseObject, error) {
	return s.circle.ApproveMember(ctx, req)
}

func (s *Server) UpdateCircleMemberRole(ctx context.Context, req gen.UpdateCircleMemberRoleRequestObject) (gen.UpdateCircleMemberRoleResponseObject, error) {
	return s.circle.UpdateCircleMemberRole(ctx, req)
}

// --- users ---

func (s *Server) ListUsers(ctx context.Context, req gen.ListUsersRequestObject) (gen.ListUsersResponseObject, error) {
	return s.user.ListUsers(ctx, req)
}

func (s *Server) GetUserById(ctx context.Context, req gen.GetUserByIdRequestObject) (gen.GetUserByIdResponseObject, error) {
	return s.user.GetUserById(ctx, req)
}

func (s *Server) UpdateDisplayName(ctx context.Context, req gen.UpdateDisplayNameRequestObject) (gen.UpdateDisplayNameResponseObject, error) {
	return s.user.UpdateDisplayName(ctx, req)
}
