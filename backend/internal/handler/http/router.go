package http

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	chimw "github.com/go-chi/chi/v5/middleware"
	"github.com/rs/zerolog"

	"github.com/enoro/eiger-webapp/backend/gen"
	"github.com/enoro/eiger-webapp/backend/internal/controller"
	domainrepo "github.com/enoro/eiger-webapp/backend/internal/domain/repository"
	"github.com/enoro/eiger-webapp/backend/internal/handler/http/middleware"
	jwtpkg "github.com/enoro/eiger-webapp/backend/pkg/jwt"
)

// Mount は、ミニアプリを本体のルーターに載せるための組。
// Handler には、/api/v1/miniapps/<Name> の接頭辞を外したパスが届く。
// ミニアプリは、本体の JWTAuth を通ったリクエストだけを受け取る(認証は本体の責務)。
//
// Public が true のものは、JWT を要求せず /api/v1/<Name> に載る（LINE の Webhook など、
// 本体が別の方法（署名）で送信元を確かめるもの用）。
type Mount struct {
	Name    string
	Handler http.Handler
	Public  bool
}

func NewRouter(
	userServer gen.ServerInterface,
	circleMemberRepo domainrepo.CircleMemberRepository,
	eventRepo domainrepo.EventRepository,
	jwtGen *jwtpkg.Generator,
	blacklist domainrepo.TokenBlacklistRepository,
	requireRegistered func(http.Handler) http.Handler,
	log zerolog.Logger,
	mounts ...Mount,
) http.Handler {
	r := chi.NewRouter()
	apiWrapper := gen.ServerInterfaceWrapper{Handler: userServer, ErrorHandlerFunc: controller.RequestErrorHandler}

	r.Use(chimw.Recoverer)
	r.Use(chimw.RequestID)
	r.Use(middleware.CORS)
	r.Use(middleware.Logger(log))

	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"status":"ok"}`))
	})

	r.Route("/api/v1", func(r chi.Router) {
		// 認証不要
		r.Post("/auth/line", apiWrapper.LineAuth)

		// 認証不要の載せ物（Webhook など。送信元の確認はハンドラ自身が行う）
		for _, m := range mounts {
			if m.Public {
				r.Mount("/"+m.Name, http.StripPrefix("/api/v1/"+m.Name, m.Handler))
			}
		}

		// ログイン必須・登録状況を問わない（登録の入口と、登録状況の確認）
		r.Group(func(r chi.Router) {
			r.Use(middleware.JWTAuth(jwtGen, blacklist))

			r.Post("/auth/logout", apiWrapper.Logout)

			// 初期登録
			r.Post("/auth/signup", apiWrapper.Signup)

			// 登録状況の確認（is_registered）。ガードが /sign_up へ誘導するために使う
			r.Get("/users/{id}", apiWrapper.GetUserById)
		})

		// ログイン必須・初期登録の完了が必要（未完了は 403）
		r.Group(func(r chi.Router) {
			r.Use(middleware.JWTAuth(jwtGen, blacklist))
			r.Use(requireRegistered)

			// サークル一覧・参加申請（一般ユーザー向け）
			r.Get("/circles", apiWrapper.ListCircles)
			r.Get("/me/circles", apiWrapper.ListMyCircles)
			r.Post("/circles/{id}/apply", apiWrapper.ApplyCircle)

			// イベント一覧・参加申請・自分のステータス・確定メンバー（403なし）
			r.Get("/circles/{circleId}/events", apiWrapper.ListEvents)
			r.Post("/events/{id}/apply", apiWrapper.ApplyEvent)
			r.Get("/events/{id}/my-status", apiWrapper.GetMyEventParticipation)
			r.Get("/events/{id}/confirmed-members", apiWrapper.ListConfirmedMembers)

			// ユーザー情報
			r.Get("/users", apiWrapper.ListUsers)
			r.Patch("/users/{id}/display-name", apiWrapper.UpdateDisplayName)
		})

		// ミニアプリ: ログイン必須。認証は本体で済ませ、ミニアプリには本人の情報(claims)を context で渡す
		r.Group(func(r chi.Router) {
			r.Use(middleware.JWTAuth(jwtGen, blacklist))
			r.Use(requireRegistered)

			for _, m := range mounts {
				if m.Public {
					continue
				}
				prefix := "/api/v1/miniapps/" + m.Name
				r.Mount("/miniapps/"+m.Name, http.StripPrefix(prefix, m.Handler))
			}
		})

		// system_admin のみ（サークル作成・削除）
		r.Group(func(r chi.Router) {
			r.Use(middleware.JWTAuth(jwtGen, blacklist))
			r.Use(middleware.RequireSystemAdmin())

			r.Post("/circles", apiWrapper.CreateCircle)
			r.Delete("/circles/{id}", apiWrapper.DeleteCircle)
		})

		// サークル admin のみ（circle_admin が自サークルを操作する）
		r.Group(func(r chi.Router) {
			r.Use(middleware.JWTAuth(jwtGen, blacklist))
			r.Use(middleware.RequireCircleAdmin(circleMemberRepo))

			r.Get("/circles/{id}/members", apiWrapper.GetCircleMembers)
			r.Post("/circles/{id}/members/{userId}/approve", apiWrapper.ApproveMember)
			r.Patch("/circles/{id}/members/{userId}/role", apiWrapper.UpdateCircleMemberRole)
			r.Get("/circles/{id}/members/{userId}/form-response", func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusNotImplemented)
				w.Write([]byte(`{"error":"not implemented"}`))
			})
		})

		// イベント作成: circleId=circleID, system_admin または circle_admin
		r.Group(func(r chi.Router) {
			r.Use(middleware.JWTAuth(jwtGen, blacklist))
			r.Use(middleware.RequireSystemAdminOrCircleAdminByParam(circleMemberRepo, "circleId"))

			r.Post("/circles/{circleId}/events", apiWrapper.CreateEvent)
		})

		// イベント管理: id=eventID, system_admin または circle_admin（CircleIDをイベントから解決）
		r.Group(func(r chi.Router) {
			r.Use(middleware.JWTAuth(jwtGen, blacklist))
			r.Use(middleware.RequireSystemAdminOrCircleAdminForEvent(eventRepo, circleMemberRepo))

			r.Get("/events/{id}/participants", apiWrapper.ListEventParticipants)
			r.Put("/events/{id}/participants", apiWrapper.BulkUpdateParticipants)
			r.Patch("/events/{id}/participants/{userId}", apiWrapper.UpdateParticipantStatus)
			r.Post("/events/{id}/confirm", apiWrapper.ConfirmEvent)
		})
	})

	return r
}
