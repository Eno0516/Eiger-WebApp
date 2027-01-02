// Package event は、「イベント」ミニアプリの、本体から見える唯一の入口。
// 本体は NewHandler で受け取った http.Handler を、好きなパスに Mount するだけでよい
// (例: chi なら r.Mount("/api/v1/miniapps/event", event.NewHandler(deps)))。
// ミニアプリの内部(internal/)には、本体からは触れない。
package event

import (
	"context"
	"net/http"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/enoro/eiger-webapp/miniapps/event/backend/internal/infrastructure/migrate"
	"github.com/enoro/eiger-webapp/miniapps/event/backend/migrations"
)

// MemberDirectory は、サークルでの立場の判定。本体(サークル管理)が実装して渡す。
type MemberDirectory interface {
	// IsMember は、そのサークルの承認済みメンバー(管理者を含む)か。
	IsMember(ctx context.Context, circleID, memberID string) (bool, error)
	// IsAdmin は、そのサークルの管理者か。
	IsAdmin(ctx context.Context, circleID, memberID string) (bool, error)
}

// Identity は、リクエストから「誰が操作しているか」を取り出す。本体の認証(JWT)が実装して渡す。
// 取り出せなければ ok=false(未認証)を返す。
type Identity interface {
	MemberID(r *http.Request) (memberID string, ok bool)
}

// Deps は、本体がミニアプリに渡すもの。
type Deps struct {
	Members  MemberDirectory
	Identity Identity
	// DB が nil の場合は、memory(再起動で消える)で動く。開発・デモ用。
	// 本番は、先に Migrate を実行した DB を渡すこと。
	DB *pgxpool.Pool
}

// Migrate は、ミニアプリの DB マイグレーションを適用する。本体の起動時に、NewHandler の前に呼ぶ。
// 版管理の表は event_schema_migrations で、本体のマイグレーションとは独立している。何度呼んでも安全。
func Migrate(ctx context.Context, db *pgxpool.Pool) error {
	return migrate.Run(ctx, db, migrations.FS)
}

// NewHandler は、イベント API の http.Handler を返す。
// ルートは、この後の変更で追加していく(現時点では、どのパスも 404)。
func NewHandler(Deps) http.Handler {
	return http.NewServeMux()
}
