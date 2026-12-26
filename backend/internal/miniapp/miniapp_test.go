package miniapp_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/rs/zerolog"

	"github.com/enoro/eiger-webapp/backend/internal/domain/entity"
	httphandler "github.com/enoro/eiger-webapp/backend/internal/handler/http"
	"github.com/enoro/eiger-webapp/backend/internal/miniapp"
	memrepo "github.com/enoro/eiger-webapp/backend/internal/repository/memory"
	jwtpkg "github.com/enoro/eiger-webapp/backend/pkg/jwt"
)

// 本体のログイン(JWT)とサークルのメンバー情報で、ミニアプリが動くことを、本体のルーター越しに確認する。
type fixture struct {
	router http.Handler
	jwtGen *jwtpkg.Generator
}

func newFixture(t *testing.T) fixture {
	t.Helper()
	members := memrepo.NewCircleMemberRepository()
	for _, m := range []entity.CircleMember{
		{CircleID: "circle-1", UserID: "member-1", Role: entity.CircleRoleMember},
		{CircleID: "circle-1", UserID: "admin-1", Role: entity.CircleRoleAdmin},
		{CircleID: "circle-1", UserID: "applicant-1", Role: entity.CircleRoleVisitor}, // 参加申請中
	} {
		m := m
		if err := members.Upsert(context.Background(), &m); err != nil {
			t.Fatal(err)
		}
	}
	mounts, err := miniapp.Mounts(context.Background(), nil, members, memrepo.NewUserProfileRepository())
	if err != nil {
		t.Fatalf("ミニアプリを組み立てられるはず: %v", err)
	}
	jwtGen := jwtpkg.NewGenerator("test-secret", 0)
	router := httphandler.NewRouter(nil, members, nil, jwtGen, memrepo.NewTokenBlacklistRepository(), func(next http.Handler) http.Handler { return next }, zerolog.Nop(), mounts...)
	return fixture{router: router, jwtGen: jwtGen}
}

func (f fixture) listCars(t *testing.T, userID string) int {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/miniapps/car/circles/circle-1/cars", nil)
	if userID != "" {
		token, err := f.jwtGen.Generate(userID, false)
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	f.router.ServeHTTP(rec, req)
	return rec.Code
}

func TestMounts_サークルのメンバーは車の一覧を見られる(t *testing.T) {
	f := newFixture(t)
	for _, user := range []string{"member-1", "admin-1"} {
		if code := f.listCars(t, user); code != http.StatusOK {
			t.Errorf("%s は 200 のはず: %d", user, code)
		}
	}
}

func TestMounts_メンバーでない人は403(t *testing.T) {
	f := newFixture(t)
	for _, user := range []string{"stranger", "applicant-1"} { // 他人 / 参加申請中(未承認)
		if code := f.listCars(t, user); code != http.StatusForbidden {
			t.Errorf("%s は 403 のはず: %d", user, code)
		}
	}
}

func TestMounts_ログインしていないと401(t *testing.T) {
	if code := newFixture(t).listCars(t, ""); code != http.StatusUnauthorized {
		t.Errorf("401 のはず: %d", code)
	}
}

func (f fixture) callEvent(t *testing.T, method, path, userID, body string) int {
	t.Helper()
	req := httptest.NewRequest(method, "/api/v1/miniapps/event"+path, strings.NewReader(body))
	if userID != "" {
		token, err := f.jwtGen.Generate(userID, false)
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	f.router.ServeHTTP(rec, req)
	return rec.Code
}

func TestMounts_イベントのミニアプリが本体のログインとサークルの立場の判定につながっている(t *testing.T) {
	f := newFixture(t)
	const create = `{"title":"新歓BBQ","date":"2026-12-24"}`
	cases := []struct {
		name, method, path, user, body string
		want                           int
	}{
		{"ログインしていないと 401", "GET", "/circles/circle-1/events", "", "", http.StatusUnauthorized},
		{"サークルのメンバーは一覧を見られる", "GET", "/circles/circle-1/events", "member-1", "", http.StatusOK},
		{"参加申請中(未承認)の人は 403", "GET", "/circles/circle-1/events", "applicant-1", "", http.StatusForbidden},
		{"他人は 403", "GET", "/circles/circle-1/events", "stranger", "", http.StatusForbidden},
		{"一般メンバーはイベントを作れない", "POST", "/circles/circle-1/events", "member-1", create, http.StatusForbidden},
		{"サークルの管理者はイベントを作れる", "POST", "/circles/circle-1/events", "admin-1", create, http.StatusCreated},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := f.callEvent(t, c.method, c.path, c.user, c.body); got != c.want {
				t.Errorf("%d のはず: %d", c.want, got)
			}
		})
	}
}
