package middleware_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/enoro/eiger-webapp/backend/internal/domain/entity"
	domainrepo "github.com/enoro/eiger-webapp/backend/internal/domain/repository"
	"github.com/enoro/eiger-webapp/backend/internal/handler/http/middleware"
	"github.com/enoro/eiger-webapp/backend/internal/repository/memory"
	"github.com/enoro/eiger-webapp/backend/pkg/jwt"
)

// DB が失敗する状況を作るための fake。
type brokenMembers struct {
	domainrepo.CircleMemberRepository
}

func (brokenMembers) FindByCircleAndUser(context.Context, string, string) (*entity.CircleMember, error) {
	return nil, errors.New("connection refused")
}

type brokenEvents struct{ domainrepo.EventRepository }

func (brokenEvents) FindByID(context.Context, string) (*entity.Event, error) {
	return nil, errors.New("connection refused")
}

// ユーザー u1 がサークル c1 の管理者であるリポジトリを返す。
func membersWithAdmin(t *testing.T) *memory.CircleMemberRepository {
	t.Helper()
	members := memory.NewCircleMemberRepository()
	require.NoError(t, members.Upsert(context.Background(), &entity.CircleMember{CircleID: "c1", UserID: "u1", Role: entity.CircleRoleAdmin}))
	return members
}

// ユーザー u1 が、URL パラメータを指定して guard を通ったときのステータスを返す。
func statusThrough(guard func(http.Handler) http.Handler, paramName, paramValue string) int {
	next := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusOK) })
	params := chi.NewRouteContext()
	params.URLParams.Add(paramName, paramValue)
	ctx := context.WithValue(context.Background(), chi.RouteCtxKey, params)
	ctx = context.WithValue(ctx, middleware.ClaimsKey, &jwt.Claims{UserID: "u1"})
	rec := httptest.NewRecorder()
	guard(next).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil).WithContext(ctx))
	return rec.Code
}

func TestRequireCircleAdmin(t *testing.T) {
	t.Run("正常系", func(t *testing.T) {
		t.Run("サークルの管理者は通る", func(t *testing.T) {
			// Arrange
			guard := middleware.RequireCircleAdmin(membersWithAdmin(t))

			// Act
			status := statusThrough(guard, "id", "c1")

			// Assert
			assert.Equal(t, http.StatusOK, status)
		})
	})

	t.Run("異常系", func(t *testing.T) {
		t.Run("メンバーでない人は403", func(t *testing.T) {
			// Arrange
			guard := middleware.RequireCircleAdmin(memory.NewCircleMemberRepository())

			// Act
			status := statusThrough(guard, "id", "c1")

			// Assert
			assert.Equal(t, http.StatusForbidden, status)
		})

		t.Run("メンバーの確認でDBが失敗すると500", func(t *testing.T) {
			// Arrange
			guard := middleware.RequireCircleAdmin(brokenMembers{})

			// Act
			status := statusThrough(guard, "id", "c1")

			// Assert
			assert.Equal(t, http.StatusInternalServerError, status)
		})
	})
}

func TestRequireSystemAdminOrCircleAdminByParam(t *testing.T) {
	t.Run("正常系", func(t *testing.T) {
		t.Run("指定されたサークルの管理者は通る", func(t *testing.T) {
			// Arrange
			guard := middleware.RequireSystemAdminOrCircleAdminByParam(membersWithAdmin(t), "circleId")

			// Act
			status := statusThrough(guard, "circleId", "c1")

			// Assert
			assert.Equal(t, http.StatusOK, status)
		})
	})

	t.Run("異常系", func(t *testing.T) {
		t.Run("メンバーの確認でDBが失敗すると500", func(t *testing.T) {
			// Arrange
			guard := middleware.RequireSystemAdminOrCircleAdminByParam(brokenMembers{}, "circleId")

			// Act
			status := statusThrough(guard, "circleId", "c1")

			// Assert
			assert.Equal(t, http.StatusInternalServerError, status)
		})
	})
}

func TestRequireSystemAdminOrCircleAdminForEvent(t *testing.T) {
	t.Run("正常系", func(t *testing.T) {
		t.Run("イベントのサークルの管理者は通る", func(t *testing.T) {
			// Arrange
			events := memory.NewEventRepository()
			require.NoError(t, events.Create(context.Background(), &entity.Event{ID: "e1", CircleID: "c1"}))
			guard := middleware.RequireSystemAdminOrCircleAdminForEvent(events, membersWithAdmin(t))

			// Act
			status := statusThrough(guard, "id", "e1")

			// Assert
			assert.Equal(t, http.StatusOK, status)
		})
	})

	t.Run("異常系", func(t *testing.T) {
		t.Run("イベントが存在しないと404", func(t *testing.T) {
			// Arrange
			guard := middleware.RequireSystemAdminOrCircleAdminForEvent(memory.NewEventRepository(), memory.NewCircleMemberRepository())

			// Act
			status := statusThrough(guard, "id", "e1")

			// Assert
			assert.Equal(t, http.StatusNotFound, status)
		})

		t.Run("イベントの取得でDBが失敗すると500", func(t *testing.T) {
			// Arrange
			guard := middleware.RequireSystemAdminOrCircleAdminForEvent(brokenEvents{}, memory.NewCircleMemberRepository())

			// Act
			status := statusThrough(guard, "id", "e1")

			// Assert
			assert.Equal(t, http.StatusInternalServerError, status)
		})
	})
}
