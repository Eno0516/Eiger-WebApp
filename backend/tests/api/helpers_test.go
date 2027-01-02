//go:build api

package api_test

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/rs/zerolog"
	"github.com/stretchr/testify/require"

	"github.com/enoro/eiger-webapp/backend/gen"
	"github.com/enoro/eiger-webapp/backend/internal/controller"
	httphandler "github.com/enoro/eiger-webapp/backend/internal/handler/http"
	"github.com/enoro/eiger-webapp/backend/internal/handler/http/middleware"
	"github.com/enoro/eiger-webapp/backend/internal/repository/memory"
	authuc "github.com/enoro/eiger-webapp/backend/internal/usecase/auth"
	circleuc "github.com/enoro/eiger-webapp/backend/internal/usecase/circle"
	eventuc "github.com/enoro/eiger-webapp/backend/internal/usecase/event"
	userusecase "github.com/enoro/eiger-webapp/backend/internal/usecase/user"
	jwtpkg "github.com/enoro/eiger-webapp/backend/pkg/jwt"
)

const testJWTSecret = "test-secret"

// =============================================================================
// JWT / リクエストヘルパー
// =============================================================================

func makeToken(t *testing.T, userID string, isSystemAdmin bool) string {
	t.Helper()
	gen := jwtpkg.NewGenerator(testJWTSecret, time.Hour)
	token, err := gen.Generate(userID, isSystemAdmin)
	require.NoError(t, err)
	return token
}

func doRequest(t *testing.T, method, url, token string, body any) *http.Response {
	t.Helper()
	var bodyReader io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		require.NoError(t, err)
		bodyReader = bytes.NewReader(b)
	}
	req, err := http.NewRequest(method, url, bodyReader)
	require.NoError(t, err)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	return resp
}

func decodeJSON(t *testing.T, resp *http.Response, dst any) {
	t.Helper()
	defer resp.Body.Close()
	if err := json.NewDecoder(resp.Body).Decode(dst); err != nil {
		t.Fatalf("decode response: %v", err)
	}
}

// =============================================================================
// テストサーバービルダー
// =============================================================================

func newTestServer(t *testing.T, cfg apiTestConfig) *httptest.Server {
	t.Helper()
	log := zerolog.Nop()
	jwtGen := jwtpkg.NewGenerator(testJWTSecret, time.Hour)
	tokenBlacklist := memory.NewTokenBlacklistRepository()
	logoutUC := authuc.NewLogoutUseCase(tokenBlacklist)

	// auth
	var lineVerifyUC *authuc.LineVerifyUseCase
	if cfg.lineVerifier != nil {
		lineVerifyUC = authuc.NewLineVerifyUseCase(cfg.lineVerifier)
	}
	var issueTokenUC *authuc.IssueTokenUseCase
	if cfg.jwtGenUC != nil {
		issueTokenUC = authuc.NewIssueTokenUseCase(cfg.jwtGenUC)
	}
	var registerUC *authuc.RegisterUseCase
	if cfg.userRepo != nil && cfg.userProfileRepo != nil {
		registerUC = authuc.NewRegisterUseCase(cfg.userRepo, cfg.userProfileRepo, log)
	}

	// user
	var getOrCreateUC *userusecase.GetOrCreateUserUseCase
	if cfg.userRepo != nil {
		getOrCreateUC = userusecase.NewGetOrCreateUserUseCase(cfg.userRepo, log)
	}

	// user
	var getUserUC *userusecase.GetUserUseCase
	if cfg.userRepo != nil && cfg.userProfileRepo != nil {
		getUserUC = userusecase.NewGetUserUseCase(cfg.userRepo, cfg.userProfileRepo)
	}
	var updateDisplayNameUC *userusecase.UpdateDisplayNameUseCase
	if cfg.userRepo != nil && cfg.userProfileRepo != nil {
		updateDisplayNameUC = userusecase.NewUpdateDisplayNameUseCase(cfg.userRepo, cfg.userProfileRepo, log)
	}

	// circle use cases（admin/circle 両ハンドラで共有）
	var listCirclesUC *circleuc.ListCirclesUseCase
	if cfg.circleRepo != nil {
		listCirclesUC = circleuc.NewListCirclesUseCase(cfg.circleRepo)
	}
	var listMyCirclesUC *circleuc.ListMyCirclesUseCase
	if cfg.circleMemberRepo != nil {
		listMyCirclesUC = circleuc.NewListMyCirclesUseCase(cfg.circleMemberRepo)
	}
	var getCircleMembersUC *circleuc.GetCircleMembersUseCase
	if cfg.circleMemberRepo != nil {
		getCircleMembersUC = circleuc.NewGetCircleMembersUseCase(cfg.circleMemberRepo)
	}
	var updateMemberRoleUC *authuc.UpdateCircleMemberRoleUseCase
	if cfg.circleMemberRepo != nil {
		updateMemberRoleUC = authuc.NewUpdateCircleMemberRoleUseCase(cfg.circleMemberRepo)
	}

	var createCircleUC *circleuc.CreateCircleUseCase
	if cfg.circleRepo != nil {
		createCircleUC = circleuc.NewCreateCircleUseCase(cfg.circleRepo)
	}
	var deleteCircleUC *circleuc.DeleteCircleUseCase
	if cfg.circleRepo != nil {
		deleteCircleUC = circleuc.NewDeleteCircleUseCase(cfg.circleRepo)
	}
	var applyCircleUC *circleuc.ApplyCircleUseCase
	if cfg.circleRepo != nil && cfg.circleMemberRepo != nil {
		applyCircleUC = circleuc.NewApplyCircleUseCase(cfg.circleRepo, cfg.circleMemberRepo, cfg.userRepo, cfg.userProfileRepo, circleuc.NopNotifier{})
	}
	var approveMemberUC *circleuc.ApproveMemberUseCase
	if cfg.circleMemberRepo != nil {
		approveMemberUC = circleuc.NewApproveMemberUseCase(cfg.circleMemberRepo, cfg.circleRepo, cfg.userRepo, circleuc.NopNotifier{})
	}
	circleController := controller.NewCircleController(
		listCirclesUC, listMyCirclesUC, createCircleUC, deleteCircleUC, applyCircleUC,
		getCircleMembersUC, approveMemberUC, updateMemberRoleUC,
	)

	// event handler
	var createEventUC *eventuc.CreateEventUseCase
	if cfg.eventRepo != nil {
		createEventUC = eventuc.NewCreateEventUseCase(cfg.eventRepo)
	}
	var listEventsUC *eventuc.ListEventsUseCase
	if cfg.eventRepo != nil {
		listEventsUC = eventuc.NewListEventsUseCase(cfg.eventRepo)
	}
	var applyEventUC *eventuc.ApplyEventUseCase
	if cfg.eventRepo != nil && cfg.eventParticipantRepo != nil {
		applyEventUC = eventuc.NewApplyEventUseCase(cfg.eventRepo, cfg.eventParticipantRepo)
	}
	var updateStatusUC *eventuc.UpdateParticipantStatusUseCase
	if cfg.eventParticipantRepo != nil {
		updateStatusUC = eventuc.NewUpdateParticipantStatusUseCase(cfg.eventParticipantRepo)
	}
	var bulkUpdateUC *eventuc.BulkUpdateParticipantsUseCase
	if cfg.eventParticipantRepo != nil {
		bulkUpdateUC = eventuc.NewBulkUpdateParticipantsUseCase(cfg.eventParticipantRepo)
	}
	var confirmEventUC *eventuc.ConfirmEventUseCase
	if cfg.eventRepo != nil && cfg.eventParticipantRepo != nil {
		confirmEventUC = eventuc.NewConfirmEventUseCase(cfg.eventRepo, cfg.eventParticipantRepo)
	}
	eventController := controller.NewEventController(
		cfg.eventRepo, cfg.eventParticipantRepo,
		createEventUC, listEventsUC, applyEventUC,
		updateStatusUC, bulkUpdateUC, confirmEventUC,
	)

	// ── Generated server (OpenAPI strict handler) ──────────────────────────────
	server := controller.NewServer(getUserUC, updateDisplayNameUC, lineVerifyUC, getOrCreateUC, issueTokenUC, registerUC, logoutUC, circleController, eventController, log)
	userServer := gen.NewStrictHandlerWithOptions(server, nil, gen.StrictHTTPServerOptions{
		RequestErrorHandlerFunc:  controller.RequestErrorHandler,
		ResponseErrorHandlerFunc: controller.NewResponseErrorHandler(log),
	})

	requireRegistered := func(next http.Handler) http.Handler { return next }
	if cfg.enforceRegistration {
		requireRegistered = middleware.RequireRegistered(cfg.userRepo, cfg.userProfileRepo)
	}
	router := httphandler.NewRouter(
		userServer, cfg.circleMemberRepo, cfg.eventRepo, jwtGen, tokenBlacklist, requireRegistered, log,
	)
	return httptest.NewServer(router)
}
