package http_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/rs/zerolog"

	httphandler "github.com/enoro/eiger-webapp/backend/internal/handler/http"
	memrepo "github.com/enoro/eiger-webapp/backend/internal/repository/memory"
	jwtpkg "github.com/enoro/eiger-webapp/backend/pkg/jwt"
)

// ミニアプリを載せたルーターと、ログイン済みのトークンを用意する。
func newRouter(t *testing.T, mounts ...httphandler.Mount) (http.Handler, string) {
	t.Helper()
	jwtGen := jwtpkg.NewGenerator("test-secret", 0)
	token, err := jwtGen.Generate("user-1", false)
	if err != nil {
		t.Fatal(err)
	}
	router := httphandler.NewRouter(nil, nil, nil, jwtGen, memrepo.NewTokenBlacklistRepository(), func(next http.Handler) http.Handler { return next }, zerolog.Nop(), mounts...)
	return router, token
}

func get(h http.Handler, path, token string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodGet, path, nil)
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

// ミニアプリは、本体の /api/v1/miniapps/<name> 配下に載る。ミニアプリ側には、その接頭辞が外れたパスが届く。
func TestNewRouter_ミニアプリは接頭辞を外したパスで受け取る(t *testing.T) {
	echo := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("path=" + r.URL.Path))
	})
	router, token := newRouter(t, httphandler.Mount{Name: "sample", Handler: echo})

	rec := get(router, "/api/v1/miniapps/sample/circles/c1/cars", token)
	if rec.Code != http.StatusOK || rec.Body.String() != "path=/circles/c1/cars" {
		t.Errorf("接頭辞を外したパスが届くはず: %d %q", rec.Code, rec.Body.String())
	}
}

// 認証は本体の責務。トークンの無いリクエストは、ミニアプリに届く前に 401 になる。
func TestNewRouter_ミニアプリはログインしていないと呼べない(t *testing.T) {
	reached := false
	spy := http.HandlerFunc(func(http.ResponseWriter, *http.Request) { reached = true })
	router, _ := newRouter(t, httphandler.Mount{Name: "sample", Handler: spy})

	rec := get(router, "/api/v1/miniapps/sample/anything", "")
	if rec.Code != http.StatusUnauthorized || reached {
		t.Errorf("本体で 401 になりミニアプリには届かないはず: %d reached=%v", rec.Code, reached)
	}
}

func TestNewRouter_ミニアプリを載せても本体のルートは変わらない(t *testing.T) {
	router, _ := newRouter(t, httphandler.Mount{Name: "sample", Handler: http.NotFoundHandler()})

	if rec := get(router, "/health", ""); rec.Code != http.StatusOK {
		t.Errorf("/health は 200 のまま: %d", rec.Code)
	}
}

func TestNewRouter_載せていないミニアプリは404(t *testing.T) {
	router, token := newRouter(t, httphandler.Mount{Name: "sample", Handler: http.NotFoundHandler()})

	if rec := get(router, "/api/v1/miniapps/other/anything", token); rec.Code != http.StatusNotFound {
		t.Errorf("未登録のミニアプリは 404 のはず: %d", rec.Code)
	}
}

// Webhook など Public の載せ物は、JWT なしで届く（送信元の確認は載せ物自身が行う）。
func TestNewRouter_Publicな載せ物はJWTなしで届く(t *testing.T) {
	echo := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("path=" + r.URL.Path))
	})
	router, _ := newRouter(t, httphandler.Mount{Name: "line", Handler: echo, Public: true})

	rec := get(router, "/api/v1/line/webhook", "")

	if rec.Code != http.StatusOK || rec.Body.String() != "path=/webhook" {
		t.Fatalf("code=%d body=%q", rec.Code, rec.Body.String())
	}
}
