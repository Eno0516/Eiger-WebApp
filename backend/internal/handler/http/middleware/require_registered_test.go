package middleware_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/enoro/eiger-webapp/backend/internal/domain/entity"
	"github.com/enoro/eiger-webapp/backend/internal/handler/http/middleware"
	"github.com/enoro/eiger-webapp/backend/internal/repository/memory"
	"github.com/enoro/eiger-webapp/backend/pkg/jwt"
)

// 登録状況を持つユーザーを用意し、RequireRegistered を通したときのステータスを返す。
func callWithUser(t *testing.T, u *entity.User, profile *entity.UserProfile) (status int, reached bool) {
	t.Helper()
	users := memory.NewUserRepository()
	profiles := memory.NewUserProfileRepository()
	created, err := users.Create(context.Background(), u)
	require.NoError(t, err)
	if profile != nil {
		profile.UserID = created.ID
		_, err := profiles.Create(context.Background(), profile)
		require.NoError(t, err)
	}
	if u.IsRegistered {
		created.IsRegistered = true
		_, err := users.Update(context.Background(), created)
		require.NoError(t, err)
	}

	next := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		reached = true
		w.WriteHeader(http.StatusOK)
	})
	h := middleware.RequireRegistered(users, profiles)(next)

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req = req.WithContext(context.WithValue(req.Context(), middleware.ClaimsKey, &jwt.Claims{UserID: created.ID}))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec.Code, reached
}

func completeProfile() *entity.UserProfile {
	return &entity.UserProfile{DisplayName: "たろう", University: "大阪大学", Faculty: "工学部", Grade: entity.GradeB2}
}

func TestRequireRegistered(t *testing.T) {
	t.Run("登録が完了しているユーザーは通す", func(t *testing.T) {
		status, reached := callWithUser(t, &entity.User{LineUserID: "l1", IsRegistered: true}, completeProfile())

		assert.Equal(t, http.StatusOK, status)
		assert.True(t, reached)
	})

	t.Run("未登録のユーザーは 403 で、次のハンドラに届かない", func(t *testing.T) {
		status, reached := callWithUser(t, &entity.User{LineUserID: "l2"}, nil)

		assert.Equal(t, http.StatusForbidden, status)
		assert.False(t, reached)
	})

	t.Run("登録済みでも必須項目が欠けているユーザーは 403", func(t *testing.T) {
		p := completeProfile()
		p.Faculty = ""
		status, reached := callWithUser(t, &entity.User{LineUserID: "l3", IsRegistered: true}, p)

		assert.Equal(t, http.StatusForbidden, status)
		assert.False(t, reached)
	})

	t.Run("認証情報（claims）が無ければ 401", func(t *testing.T) {
		h := middleware.RequireRegistered(memory.NewUserRepository(), memory.NewUserProfileRepository())(
			http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusOK) }),
		)
		rec := httptest.NewRecorder()

		h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))

		assert.Equal(t, http.StatusUnauthorized, rec.Code)
	})
}
