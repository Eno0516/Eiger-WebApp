package middleware_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"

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

func statusThrough(guard func(http.Handler) http.Handler) int {
	next := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusOK) })
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req = req.WithContext(context.WithValue(req.Context(), middleware.ClaimsKey, &jwt.Claims{UserID: "u1"}))
	rec := httptest.NewRecorder()
	guard(next).ServeHTTP(rec, req)
	return rec.Code
}

func TestRequireCircleAdmin_DB障害(t *testing.T) {
	members := memory.NewCircleMemberRepository()

	cases := []struct {
		name  string
		guard func(http.Handler) http.Handler
		want  int
	}{
		{"メンバーでない人は 403", middleware.RequireCircleAdmin(members), http.StatusForbidden},
		{"メンバーの確認で DB が失敗すると 500", middleware.RequireCircleAdmin(brokenMembers{}), http.StatusInternalServerError},
		{"サークル指定の確認で DB が失敗すると 500", middleware.RequireSystemAdminOrCircleAdminByParam(brokenMembers{}, "circleId"), http.StatusInternalServerError},
		{"存在しないイベントは 403", middleware.RequireSystemAdminOrCircleAdminForEvent(memory.NewEventRepository(), members), http.StatusForbidden},
		{"イベントの取得で DB が失敗すると 500", middleware.RequireSystemAdminOrCircleAdminForEvent(brokenEvents{}, members), http.StatusInternalServerError},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, statusThrough(tc.guard))
		})
	}
}
