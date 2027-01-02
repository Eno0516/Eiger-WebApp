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
	event  *EventController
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
	event *EventController,
	log zerolog.Logger,
) *Server {
	return &Server{
		user:   NewUserController(getUC, updateDisplayNameUC),
		auth:   NewAuthController(lineVerifyUC, getOrCreateUC, issueTokenUC, registerUC, logoutUC, log),
		circle: circle,
		event:  event,
	}
}

// NewResponseErrorHandler は、usecase が返した error を、変換の表を使って
// ステータスコード・メッセージに変換し、{"error": "..."} 形式で返すハンドラを作る。
// 5XX は原因をエラーレベルで、4XX は理由を情報レベルで記録する（document/errors/policy.md）。
// gen.NewStrictHandlerWithOptions の StrictHTTPServerOptions に渡す。
func NewResponseErrorHandler(log zerolog.Logger) func(http.ResponseWriter, *http.Request, error) {
	return func(w http.ResponseWriter, r *http.Request, err error) {
		status := statusOf(err)
		event := log.Info()
		if status >= http.StatusInternalServerError {
			event = log.Error()
		}
		event.Err(err).Str("method", r.Method).Str("path", r.URL.Path).Int("status", status).Str("code", string(apperrors.CodeOf(err))).Msg("request failed")

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		json.NewEncoder(w).Encode(gen.Error{Error: messageOf(err)})
	}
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

// --- events ---

func (s *Server) ListEvents(ctx context.Context, req gen.ListEventsRequestObject) (gen.ListEventsResponseObject, error) {
	return s.event.ListEvents(ctx, req)
}

func (s *Server) CreateEvent(ctx context.Context, req gen.CreateEventRequestObject) (gen.CreateEventResponseObject, error) {
	return s.event.CreateEvent(ctx, req)
}

func (s *Server) ApplyEvent(ctx context.Context, req gen.ApplyEventRequestObject) (gen.ApplyEventResponseObject, error) {
	return s.event.ApplyEvent(ctx, req)
}

func (s *Server) ConfirmEvent(ctx context.Context, req gen.ConfirmEventRequestObject) (gen.ConfirmEventResponseObject, error) {
	return s.event.ConfirmEvent(ctx, req)
}

func (s *Server) BulkUpdateParticipants(ctx context.Context, req gen.BulkUpdateParticipantsRequestObject) (gen.BulkUpdateParticipantsResponseObject, error) {
	return s.event.BulkUpdateParticipants(ctx, req)
}

func (s *Server) UpdateParticipantStatus(ctx context.Context, req gen.UpdateParticipantStatusRequestObject) (gen.UpdateParticipantStatusResponseObject, error) {
	return s.event.UpdateParticipantStatus(ctx, req)
}

func (s *Server) ListEventParticipants(ctx context.Context, req gen.ListEventParticipantsRequestObject) (gen.ListEventParticipantsResponseObject, error) {
	return s.event.ListEventParticipants(ctx, req)
}

func (s *Server) GetMyEventParticipation(ctx context.Context, req gen.GetMyEventParticipationRequestObject) (gen.GetMyEventParticipationResponseObject, error) {
	return s.event.GetMyEventParticipation(ctx, req)
}

func (s *Server) ListConfirmedMembers(ctx context.Context, req gen.ListConfirmedMembersRequestObject) (gen.ListConfirmedMembersResponseObject, error) {
	return s.event.ListConfirmedMembers(ctx, req)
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
