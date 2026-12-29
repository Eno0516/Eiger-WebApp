package main

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/enoro/eiger-webapp/backend/gen"
	"github.com/enoro/eiger-webapp/backend/internal/controller"
	"github.com/enoro/eiger-webapp/backend/internal/infrastructure/config"
	"github.com/enoro/eiger-webapp/backend/internal/infrastructure/database"
	lineinfra "github.com/enoro/eiger-webapp/backend/internal/infrastructure/line"
	"github.com/enoro/eiger-webapp/backend/internal/infrastructure/logger"
	redisinfra "github.com/enoro/eiger-webapp/backend/internal/infrastructure/redis"
	"github.com/enoro/eiger-webapp/backend/internal/infrastructure/sheets"

	httphandler "github.com/enoro/eiger-webapp/backend/internal/handler/http"
	"github.com/enoro/eiger-webapp/backend/internal/handler/http/middleware"
	"github.com/enoro/eiger-webapp/backend/internal/miniapp"
	"github.com/enoro/eiger-webapp/backend/internal/repository/postgres"
	authuc "github.com/enoro/eiger-webapp/backend/internal/usecase/auth"
	circleuc "github.com/enoro/eiger-webapp/backend/internal/usecase/circle"
	eventuc "github.com/enoro/eiger-webapp/backend/internal/usecase/event"
	useruс "github.com/enoro/eiger-webapp/backend/internal/usecase/user"
	jwtpkg "github.com/enoro/eiger-webapp/backend/pkg/jwt"
	"github.com/enoro/eiger-webapp/backend/pkg/lineauth"
	"github.com/enoro/eiger-webapp/backend/pkg/linemsg"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
}

func run() error {
	// ── Config ──────────────────────────────────────────────────────────────
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}

	// ── Logger ──────────────────────────────────────────────────────────────
	log := logger.New(cfg.LogLevel, cfg.Env)

	// ── Database ─────────────────────────────────────────────────────────────
	ctx := context.Background()
	db, err := database.NewPool(ctx, cfg.DatabaseURL)
	if err != nil {
		return fmt.Errorf("connect to database: %w", err)
	}
	defer db.Close()
	log.Info().Msg("connected to database")

	// ── Redis ────────────────────────────────────────────────────────────────
	redisClient, err := redisinfra.NewClient(cfg.RedisURL)
	if err != nil {
		return fmt.Errorf("connect to redis: %w", err)
	}
	defer redisClient.Close()
	log.Info().Msg("connected to redis")

	// ── Repositories ─────────────────────────────────────────────────────────
	userRepo := postgres.NewUserRepository(db)
	userProfileRepo := postgres.NewUserProfileRepository(db)
	tokenBlacklist := redisinfra.NewTokenBlacklistRepository(redisClient)

	circleRepo := postgres.NewCircleRepository(db)
	circleMemberRepo := postgres.NewCircleMemberRepository(db)
	circleLineGroupRepo := postgres.NewCircleLineGroupRepository(db)
	eventRepo := postgres.NewEventRepository(db)
	eventParticipantRepo := postgres.NewEventParticipantRepository(db)

	// ── Infrastructure ───────────────────────────────────────────────────────
	lineVerifier := lineauth.NewVerifier(cfg.LineChannelID)
	jwtGen := jwtpkg.NewGenerator(cfg.JWTSecretKey, 0)
	if cfg.GoogleServiceAccount != "" && cfg.SignupSpreadsheetID != "" {
		credentialsJSON, err := base64.StdEncoding.DecodeString(cfg.GoogleServiceAccount)
		if err != nil {
			return fmt.Errorf("init sheets writer: %w", err)
		}
		signUpWriter, err := sheets.NewSignUpWriter(credentialsJSON, cfg.SignupSpreadsheetID, "Sheet1")
		if err != nil {
			return fmt.Errorf("init sheets writer: %w", err)
		}
		_ = signUpWriter
	} else {
		log.Warn().Msg("GOOGLE_SERVICE_ACCOUNT or SIGNUP_SPREADSHEET_ID is not set; skip sheets writer initialization")
	}

	// ── Use Cases ────────────────────────────────────────────────────────────
	lineVerifyUC := authuc.NewLineVerifyUseCase(lineVerifier)
	issueTokenUC := authuc.NewIssueTokenUseCase(jwtGen)
	registerUC := authuc.NewRegisterUseCase(userRepo, userProfileRepo, log)
	logoutUC := authuc.NewLogoutUseCase(tokenBlacklist)
	getUserUC := useruс.NewGetUserUseCase(userRepo, userProfileRepo)
	updateDisplayNameUC := useruс.NewUpdateDisplayNameUseCase(userRepo, userProfileRepo, log)
	getOrCreateUC := useruс.NewGetOrCreateUserUseCase(userRepo, log)

	// Circle use cases
	createCircleUC := circleuc.NewCreateCircleUseCase(circleRepo)
	listCirclesUC := circleuc.NewListCirclesUseCase(circleRepo)
	listMyCirclesUC := circleuc.NewListMyCirclesUseCase(circleMemberRepo)
	deleteCircleUC := circleuc.NewDeleteCircleUseCase(circleRepo)
	getCircleMembersUC := circleuc.NewGetCircleMembersUseCase(circleMemberRepo)
	// LINE 通知: トークンとシークレットが揃っているときだけ有効。なければ何も送らない。
	var notifier circleuc.MemberNotifier = circleuc.NopNotifier{}
	var lineClient *linemsg.Client
	if cfg.LineMessagingAccessToken != "" && cfg.LineMessagingChannelSecret != "" {
		lineClient = linemsg.NewClient(cfg.LineMessagingAccessToken)
		notifier = lineinfra.NewNotifier(lineClient, log)
	} else {
		log.Warn().Msg("LINE_MESSAGING_CHANNEL_ACCESS_TOKEN or LINE_MESSAGING_CHANNEL_SECRET is not set; LINE notifications and webhook are disabled")
	}
	applyCircleUC := circleuc.NewApplyCircleUseCase(circleRepo, circleMemberRepo, userRepo, userProfileRepo, notifier)
	approveMemberUC := circleuc.NewApproveMemberUseCase(circleMemberRepo, circleRepo, userRepo, notifier)
	updateMemberRoleUC := authuc.NewUpdateCircleMemberRoleUseCase(circleMemberRepo)

	// Event use cases
	createEventUC := eventuc.NewCreateEventUseCase(eventRepo)
	listEventsUC := eventuc.NewListEventsUseCase(eventRepo)
	applyEventUC := eventuc.NewApplyEventUseCase(eventRepo, eventParticipantRepo)
	updateParticipantStatusUC := eventuc.NewUpdateParticipantStatusUseCase(eventParticipantRepo)
	bulkUpdateParticipantsUC := eventuc.NewBulkUpdateParticipantsUseCase(eventParticipantRepo)
	confirmEventUC := eventuc.NewConfirmEventUseCase(eventRepo, eventParticipantRepo)

	// ── Generated server (OpenAPI strict handler) ──────────────────────────────
	circleController := controller.NewCircleController(
		listCirclesUC, listMyCirclesUC, createCircleUC, deleteCircleUC, applyCircleUC,
		getCircleMembersUC, approveMemberUC, updateMemberRoleUC,
	)
	eventController := controller.NewEventController(
		eventRepo, eventParticipantRepo,
		createEventUC, listEventsUC, applyEventUC,
		updateParticipantStatusUC, bulkUpdateParticipantsUC, confirmEventUC,
	)
	server := controller.NewServer(getUserUC, updateDisplayNameUC, lineVerifyUC, getOrCreateUC, issueTokenUC, registerUC, logoutUC, circleController, eventController, log)
	userServer := gen.NewStrictHandlerWithOptions(server, nil, gen.StrictHTTPServerOptions{
		RequestErrorHandlerFunc:  controller.RequestErrorHandler,
		ResponseErrorHandlerFunc: controller.ResponseErrorHandler,
	})

	// ── Mini apps ────────────────────────────────────────────────────────────
	miniappOpts := []miniapp.Option{miniapp.WithLineGroups(circleLineGroupRepo)}
	if lineClient != nil {
		miniappOpts = append(miniappOpts, miniapp.WithLineNotifier(userRepo, lineClient, log))
	}
	mounts, err := miniapp.Mounts(ctx, db, circleMemberRepo, userProfileRepo, miniappOpts...)
	if err != nil {
		return fmt.Errorf("mount miniapps: %w", err)
	}

	if lineClient != nil {
		approveFromLineUC := circleuc.NewApproveFromLineUseCase(userRepo, userProfileRepo, circleRepo, circleMemberRepo, approveMemberUC)
		linkLineGroupUC := circleuc.NewLinkLineGroupUseCase(userRepo, circleRepo, circleMemberRepo, circleLineGroupRepo)
		mounts = append(mounts, httphandler.Mount{
			Name:    "line",
			Handler: httphandler.NewLineWebhookHandler(cfg.LineMessagingChannelSecret, approveFromLineUC, linkLineGroupUC, lineClient, log),
			Public:  true,
		})
	}

	// 定期実行(イベントの告知の送信)。サーバーと同じ寿命で動かす。
	workerCtx, stopWorkers := context.WithCancel(ctx)
	defer stopWorkers()
	if lineClient != nil && cfg.AppBaseURL == "" {
		log.Warn().Msg("APP_BASE_URL is not set; scheduled event announcements will not be sent")
	}
	for _, w := range miniapp.Workers(db, append(miniappOpts, miniapp.WithEventPageBaseURL(cfg.AppBaseURL))...) {
		log.Info().Str("worker", w.Name).Msg("starting worker")
		go w.Run(workerCtx)
	}

	// ── Router ───────────────────────────────────────────────────────────────
	router := httphandler.NewRouter(
		userServer, circleMemberRepo, eventRepo, jwtGen, tokenBlacklist,
		middleware.RequireRegistered(userRepo, userProfileRepo), log, mounts...,
	)

	// ── Server ───────────────────────────────────────────────────────────────
	srv := &http.Server{
		Addr:         ":" + cfg.Port,
		Handler:      router,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		log.Info().Str("port", cfg.Port).Msg("starting server")
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatal().Err(err).Msg("server error")
		}
	}()

	<-quit
	log.Info().Msg("shutting down server")

	stopWorkers()
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		return fmt.Errorf("server shutdown: %w", err)
	}

	log.Info().Msg("server stopped")
	return nil
}
