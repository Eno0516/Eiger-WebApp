// Package migrate は、ミニアプリ専用の、小さなマイグレーション実行機構。
// 本体のマイグレーションと干渉しないよう、版管理の表を event_schema_migrations として別に持つ。
// 外部のマイグレーションツールには依存しない。
package migrate

import (
	"context"
	"fmt"
	"io/fs"
	"path"
	"sort"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"
)

// advisoryLockKey は、複数のプロセスが同時に起動しても、マイグレーションを 1 つずつ実行するためのロック。
const advisoryLockKey int64 = 6381002

// Run は、fsys のルートにある *.sql のうち、未適用のものを、ファイル名の順に適用する。
// 1 つのマイグレーションは 1 つのトランザクションで実行し、失敗したら、そこまでの変更も記録も残さず、以降も適用しない。
func Run(ctx context.Context, pool *pgxpool.Pool, fsys fs.FS) error {
	conn, err := pool.Acquire(ctx)
	if err != nil {
		return fmt.Errorf("接続の取得に失敗: %w", err)
	}
	defer conn.Release()

	// 版管理の表を作る処理も競合しうるため、最初にロックを取る。
	if _, err := conn.Exec(ctx, `SELECT pg_advisory_lock($1)`, advisoryLockKey); err != nil {
		return fmt.Errorf("ロックの取得に失敗: %w", err)
	}
	defer func() {
		// ロックはセッション単位。接続をプールに返す前に、必ず解放する。
		_, _ = conn.Exec(context.Background(), `SELECT pg_advisory_unlock($1)`, advisoryLockKey)
	}()

	if _, err := conn.Exec(ctx, `CREATE TABLE IF NOT EXISTS event_schema_migrations (
		version    text PRIMARY KEY,
		applied_at timestamptz NOT NULL DEFAULT now()
	)`); err != nil {
		return fmt.Errorf("版管理の表の作成に失敗: %w", err)
	}

	applied, err := appliedVersions(ctx, conn.Query)
	if err != nil {
		return err
	}

	files, err := fs.Glob(fsys, "*.sql")
	if err != nil {
		return err
	}
	sort.Strings(files)

	for _, file := range files {
		version := strings.TrimSuffix(path.Base(file), ".sql")
		if applied[version] {
			continue
		}
		body, err := fs.ReadFile(fsys, file)
		if err != nil {
			return err
		}
		tx, err := conn.Begin(ctx)
		if err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, string(body)); err != nil {
			_ = tx.Rollback(ctx)
			return fmt.Errorf("マイグレーション %s の適用に失敗: %w", version, err)
		}
		if _, err := tx.Exec(ctx, `INSERT INTO event_schema_migrations (version) VALUES ($1)`, version); err != nil {
			_ = tx.Rollback(ctx)
			return fmt.Errorf("マイグレーション %s の記録に失敗: %w", version, err)
		}
		if err := tx.Commit(ctx); err != nil {
			return fmt.Errorf("マイグレーション %s のコミットに失敗: %w", version, err)
		}
	}
	return nil
}
