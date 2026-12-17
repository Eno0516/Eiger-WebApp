// Package pgtest は、PostgreSQL を使うテストの準備を提供する。テスト以外から import しないこと。
//
// 接続先は環境変数 EVENT_TEST_DATABASE_URL で指定する(DB を作れる権限が必要。例:
// postgres://postgres:test@127.0.0.1:55432/postgres?sslmode=disable)。
// 未設定の場合、PostgreSQL を使うテストはスキップされる。
//
// テストごとに専用の DB を作って、終わったら捨てる。exclusion 制約が使う btree_gist 拡張は
// DB 単位のため、スキーマ分けではなく DB 分けにして、テスト同士が干渉しないようにしている。
package pgtest

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"os"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/enoro/eiger-webapp/miniapps/event/backend/internal/infrastructure/migrate"
	"github.com/enoro/eiger-webapp/miniapps/event/backend/migrations"
)

const envURL = "EVENT_TEST_DATABASE_URL"

// NewEmpty は、マイグレーション前の、空の専用 DB への接続を返す。
func NewEmpty(t *testing.T) *pgxpool.Pool {
	t.Helper()
	url := os.Getenv(envURL)
	if url == "" {
		t.Skipf("%s が未設定のため、PostgreSQL を使うテストをスキップします", envURL)
	}
	ctx := context.Background()

	admin, err := pgx.Connect(ctx, url)
	if err != nil {
		t.Fatalf("管理用の接続に失敗: %v", err)
	}
	defer admin.Close(ctx)

	suffix := make([]byte, 6)
	if _, err := rand.Read(suffix); err != nil {
		t.Fatal(err)
	}
	name := "event_test_" + hex.EncodeToString(suffix)
	if _, err := admin.Exec(ctx, "CREATE DATABASE "+name); err != nil {
		t.Fatalf("テスト用 DB の作成に失敗: %v", err)
	}

	cfg, err := pgxpool.ParseConfig(url)
	if err != nil {
		t.Fatal(err)
	}
	cfg.ConnConfig.Database = name
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		t.Fatalf("テスト用 DB への接続に失敗: %v", err)
	}
	t.Cleanup(func() {
		pool.Close()
		cleanup, err := pgx.Connect(context.Background(), url)
		if err != nil {
			t.Logf("後始末の接続に失敗: %v", err)
			return
		}
		defer cleanup.Close(context.Background())
		if _, err := cleanup.Exec(context.Background(), "DROP DATABASE IF EXISTS "+name+" WITH (FORCE)"); err != nil {
			t.Logf("テスト用 DB の削除に失敗: %v", err)
		}
	})
	return pool
}

// New は、本番と同じマイグレーションを適用済みの、専用 DB への接続を返す。
func New(t *testing.T) *pgxpool.Pool {
	t.Helper()
	pool := NewEmpty(t)
	if err := migrate.Run(context.Background(), pool, migrations.FS); err != nil {
		t.Fatalf("マイグレーションに失敗: %v", err)
	}
	return pool
}
