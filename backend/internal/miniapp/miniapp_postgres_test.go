package miniapp_test

import (
	"context"
	"fmt"
	"net/url"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/enoro/eiger-webapp/backend/internal/miniapp"
	memrepo "github.com/enoro/eiger-webapp/backend/internal/repository/memory"
)

// 使い捨ての DB を作って、そこに繋いだプールを返す。TEST_DATABASE_URL(DB を作れる権限の接続先)が未設定ならスキップ。
func newEmptyDB(t *testing.T) *pgxpool.Pool {
	t.Helper()
	adminURL := os.Getenv("TEST_DATABASE_URL")
	if adminURL == "" {
		t.Skip("TEST_DATABASE_URL が未設定のためスキップ")
	}
	ctx := context.Background()
	admin, err := pgxpool.New(ctx, adminURL)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(admin.Close)

	name := fmt.Sprintf("eiger_miniapp_test_%d", time.Now().UnixNano())
	if _, err := admin.Exec(ctx, "CREATE DATABASE "+name); err != nil {
		t.Fatalf("テスト用 DB を作れない: %v", err)
	}
	t.Cleanup(func() { _, _ = admin.Exec(ctx, "DROP DATABASE "+name+" WITH (FORCE)") })

	u, err := url.Parse(adminURL)
	if err != nil {
		t.Fatal(err)
	}
	u.Path = "/" + name
	pool, err := pgxpool.New(ctx, u.String())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	return pool
}

// 本体の起動で、ミニアプリのマイグレーションが、本体の表とは別の版管理の表で適用される。
func TestMounts_起動時にミニアプリのマイグレーションが適用される(t *testing.T) {
	ctx := context.Background()
	db := newEmptyDB(t)

	if _, err := miniapp.Mounts(ctx, db, memrepo.NewCircleMemberRepository(), memrepo.NewUserProfileRepository()); err != nil {
		t.Fatalf("マイグレーションできるはず: %v", err)
	}

	var n int
	if err := db.QueryRow(ctx, `SELECT count(*) FROM car_schema_migrations`).Scan(&n); err != nil || n == 0 {
		t.Errorf("car_schema_migrations に適用済みの版が記録されるはず: n=%d err=%v", n, err)
	}
	if err := db.QueryRow(ctx, `SELECT count(*) FROM car_cars`).Scan(&n); err != nil {
		t.Errorf("car_cars が作られているはず: %v", err)
	}
}

func TestMounts_再起動しても何度でも安全(t *testing.T) {
	ctx := context.Background()
	db := newEmptyDB(t)

	for i := 0; i < 2; i++ {
		if _, err := miniapp.Mounts(ctx, db, memrepo.NewCircleMemberRepository(), memrepo.NewUserProfileRepository()); err != nil {
			t.Fatalf("%d 回目の起動でも成功するはず: %v", i+1, err)
		}
	}
}
