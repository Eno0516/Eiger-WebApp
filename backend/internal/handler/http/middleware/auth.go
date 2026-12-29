package middleware

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"

	"github.com/enoro/eiger-webapp/backend/internal/domain/entity"
	domainrepo "github.com/enoro/eiger-webapp/backend/internal/domain/repository"
	"github.com/enoro/eiger-webapp/backend/pkg/apperrors"
	"github.com/enoro/eiger-webapp/backend/pkg/jwt"
	"github.com/rs/zerolog/log"
)

type contextKey string

const ClaimsKey contextKey = "claims"

func writeUnauthorized(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusUnauthorized)
	json.NewEncoder(w).Encode(map[string]string{"error": "unauthorized"}) //nolint:errcheck
}

func writeForbidden(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusForbidden)
	json.NewEncoder(w).Encode(map[string]string{"error": "forbidden"}) //nolint:errcheck
}

func writeNotFound(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusNotFound)
	json.NewEncoder(w).Encode(map[string]string{"error": "not found"}) //nolint:errcheck
}

func writeInternalError(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusInternalServerError)
	json.NewEncoder(w).Encode(map[string]string{"error": "internal server error"}) //nolint:errcheck
}

// JWTAuth は Authorization: Bearer <token> を検証するミドルウェア。
// トークンが無効またはブラックリスト済みの場合は 401 を返す。
func JWTAuth(jwtGen *jwt.Generator, blacklist domainrepo.TokenBlacklistRepository) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			authHeader := r.Header.Get("Authorization")
			tokenStr := strings.TrimPrefix(authHeader, "Bearer ")
			if tokenStr == authHeader || tokenStr == "" {
				writeUnauthorized(w)
				return
			}
			claims, err := jwtGen.Parse(tokenStr)
			if err != nil {
				writeUnauthorized(w)
				return
			}
			blacklisted, err := blacklist.IsBlacklisted(r.Context(), claims.ID)
			if err != nil {
				log.Error().Err(err).Msg("blacklist check failed")
				writeUnauthorized(w)
				return
			}
			if blacklisted {
				writeUnauthorized(w)
				return
			}
			ctx := context.WithValue(r.Context(), ClaimsKey, claims)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// writeLookupError は、権限の確認に使う取得が失敗したときの応答を書く。
// 対象がないときは notFoundStatus、それ以外（DB の障害など）は原因を記録して 500。
func writeLookupError(w http.ResponseWriter, err error, msg string, notFoundStatus int) {
	if errors.Is(err, apperrors.ErrNotFound) {
		if notFoundStatus == http.StatusNotFound {
			writeNotFound(w)
		} else {
			writeForbidden(w)
		}
		return
	}
	log.Error().Err(err).Msg(msg)
	writeInternalError(w)
}

// RequireSystemAdmin は is_system_admin = true のユーザーのみ通すミドルウェア。
// JWTAuth の後に使用すること。
func RequireSystemAdmin() func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			claims, ok := ClaimsFromContext(r.Context())
			if !ok || !claims.IsSystemAdmin {
				writeForbidden(w)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

// RequireRegistered は、初期登録が完了している（登録フラグが true で必須項目も揃っている）
// ユーザーだけを通すミドルウェア。未完了なら 403 を返す。JWTAuth の後に使用すること。
// 登録の入口（POST /auth/signup）、登録状況の確認（GET /users/{id}）、logout には付けない。
func RequireRegistered(userRepo domainrepo.UserRepository, profileRepo domainrepo.UserProfileRepository) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			claims, ok := ClaimsFromContext(r.Context())
			if !ok {
				writeUnauthorized(w)
				return
			}
			u, err := userRepo.FindByID(r.Context(), claims.UserID)
			if err != nil {
				if errors.Is(err, apperrors.ErrNotFound) {
					writeForbidden(w)
					return
				}
				log.Error().Err(err).Msg("find user failed")
				writeInternalError(w)
				return
			}
			profile, err := profileRepo.FindByUserID(r.Context(), claims.UserID)
			if err != nil {
				if !errors.Is(err, apperrors.ErrNotFound) {
					log.Error().Err(err).Msg("find user profile failed")
					writeInternalError(w)
					return
				}
				profile = nil
			}
			if !u.IsRegistrationComplete(profile) {
				writeForbidden(w)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

// RequireCircleAdmin はサークル内ロールを検証するミドルウェア。
// JWTAuth の後に使用し、URL パラメータ "id" を circleID として使用する。
func RequireCircleAdmin(repo domainrepo.CircleMemberRepository) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			claims, ok := ClaimsFromContext(r.Context())
			if !ok {
				writeUnauthorized(w)
				return
			}
			circleID := chi.URLParam(r, "id")
			member, err := repo.FindByCircleAndUser(r.Context(), circleID, claims.UserID)
			if err != nil {
				writeLookupError(w, err, "find circle member failed", http.StatusForbidden)
				return
			}
			if member.Role != entity.CircleRoleAdmin {
				writeForbidden(w)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

// RequireSystemAdminOrCircleAdminByParam は system_admin、または
// URLパラメータ paramName から取得した circleID に対する circle_admin のみ通すミドルウェア。
func RequireSystemAdminOrCircleAdminByParam(repo domainrepo.CircleMemberRepository, paramName string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			claims, ok := ClaimsFromContext(r.Context())
			if !ok {
				writeUnauthorized(w)
				return
			}
			if claims.IsSystemAdmin {
				next.ServeHTTP(w, r)
				return
			}
			circleID := chi.URLParam(r, paramName)
			member, err := repo.FindByCircleAndUser(r.Context(), circleID, claims.UserID)
			if err != nil {
				writeLookupError(w, err, "find circle member failed", http.StatusForbidden)
				return
			}
			if member.Role != entity.CircleRoleAdmin {
				writeForbidden(w)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

// RequireSystemAdminOrCircleAdmin は system_admin、または指定サークル
// （URLパラメータ "id"）の circle_admin のみ通すミドルウェア。
func RequireSystemAdminOrCircleAdmin(repo domainrepo.CircleMemberRepository) func(http.Handler) http.Handler {
	return RequireSystemAdminOrCircleAdminByParam(repo, "id")
}

// RequireSystemAdminOrCircleAdminForEvent は system_admin、または
// URLパラメータ "id"（イベントID）を eventRepo.FindByID で解決した CircleID に対する
// circle_admin のみ通すミドルウェア。イベントが存在しない場合は他ルートと同様に
// 403 を返す（存在有無を一般ユーザーに開示しない）。
func RequireSystemAdminOrCircleAdminForEvent(eventRepo domainrepo.EventRepository, circleMemberRepo domainrepo.CircleMemberRepository) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			claims, ok := ClaimsFromContext(r.Context())
			if !ok {
				writeUnauthorized(w)
				return
			}
			if claims.IsSystemAdmin {
				next.ServeHTTP(w, r)
				return
			}
			eventID := chi.URLParam(r, "id")
			ev, err := eventRepo.FindByID(r.Context(), eventID)
			if err != nil {
				writeLookupError(w, err, "find event failed", http.StatusNotFound)
				return
			}
			member, err := circleMemberRepo.FindByCircleAndUser(r.Context(), ev.CircleID, claims.UserID)
			if err != nil {
				writeLookupError(w, err, "find circle member failed", http.StatusForbidden)
				return
			}
			if member.Role != entity.CircleRoleAdmin {
				writeForbidden(w)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

// ClaimsFromContext は context から JWT Claims を取り出すヘルパー。
func ClaimsFromContext(ctx context.Context) (*jwt.Claims, bool) {
	claims, ok := ctx.Value(ClaimsKey).(*jwt.Claims)
	return claims, ok
}
