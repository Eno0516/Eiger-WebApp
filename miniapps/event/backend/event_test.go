package event_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	event "github.com/enoro/eiger-webapp/miniapps/event/backend"
)

// 本体がやることを模した fake。実際は、本体のサークル管理と認証ミドルウェアが実装して渡す。
type host struct{}

func (host) IsMember(context.Context, string, string) (bool, error) { return true, nil }
func (host) IsAdmin(context.Context, string, string) (bool, error)  { return false, nil }
func (host) MemberID(r *http.Request) (string, bool) {
	id := r.Header.Get("X-Test-Member")
	return id, id != ""
}

func TestNewHandler_本体が渡すものだけで組み立てられる(t *testing.T) {
	// DB を渡さなければ memory で動く(開発・デモ用)。本体の内部には何も要らない。
	h := event.NewHandler(event.Deps{Members: host{}, Identity: host{}})

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/no-such-path", nil))
	if rec.Code != http.StatusNotFound {
		t.Errorf("未定義のパスは 404 のはず: %d", rec.Code)
	}
}

func TestNewScheduler_送る手段が揃っていないときは動かさない(t *testing.T) {
	// DB・送信手段・イベントページの URL のどれかが無ければ nil。nil の Run は、すぐ戻る(本体が条件分岐を持たなくてよい)。
	s := event.NewScheduler(event.Deps{Members: host{}, Identity: host{}})
	if s != nil {
		t.Fatal("DB が無ければ nil のはず")
	}
	done := make(chan struct{})
	go func() { s.Run(context.Background()); close(done) }()
	<-done
}
