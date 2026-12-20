package migrate_test

import (
	"context"
	"fmt"
	"sync"
	"testing"
	"testing/fstest"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/enoro/eiger-webapp/miniapps/event/backend/internal/infrastructure/migrate"
	"github.com/enoro/eiger-webapp/miniapps/event/backend/internal/testutil/pgtest"
)

func sqlFile(s string) *fstest.MapFile { return &fstest.MapFile{Data: []byte(s)} }

func count(t *testing.T, pool *pgxpool.Pool, query string) int {
	t.Helper()
	var n int
	if err := pool.QueryRow(context.Background(), query).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func TestRun(t *testing.T) {
	ctx := context.Background()

	t.Run("未適用のマイグレーションを、ファイル名の順に適用する", func(t *testing.T) {
		pool := pgtest.NewEmpty(t)
		fsys := fstest.MapFS{
			// ファイル名の順に実行されないと、002 が 001 の表を参照できず失敗する。
			"002_insert.sql": sqlFile(`INSERT INTO t (v) VALUES ('a');`),
			"001_create.sql": sqlFile(`CREATE TABLE t (v text);`),
		}
		if err := migrate.Run(ctx, pool, fsys); err != nil {
			t.Fatalf("適用できるはず: %v", err)
		}
		if n := count(t, pool, `SELECT count(*) FROM t`); n != 1 {
			t.Errorf("002 の行が入っているはず: %d", n)
		}
	})

	t.Run("適用したバージョンが、event_schema_migrations に記録される", func(t *testing.T) {
		pool := pgtest.NewEmpty(t)
		fsys := fstest.MapFS{"001_create.sql": sqlFile(`CREATE TABLE t (v text);`)}
		if err := migrate.Run(ctx, pool, fsys); err != nil {
			t.Fatal(err)
		}
		if n := count(t, pool, `SELECT count(*) FROM event_schema_migrations WHERE version = '001_create'`); n != 1 {
			t.Errorf("バージョンが記録されているはず: %d", n)
		}
	})

	t.Run("適用済みのマイグレーションは再実行されない(2 回呼んでも壊れない)", func(t *testing.T) {
		pool := pgtest.NewEmpty(t)
		fsys := fstest.MapFS{"001_create.sql": sqlFile(`CREATE TABLE t (v text);`)}
		for i := 0; i < 2; i++ {
			if err := migrate.Run(ctx, pool, fsys); err != nil {
				t.Fatalf("%d 回目: %v", i+1, err)
			}
		}
		if n := count(t, pool, `SELECT count(*) FROM event_schema_migrations`); n != 1 {
			t.Errorf("記録は 1 件のはず: %d", n)
		}
	})

	t.Run("後から追加されたマイグレーションだけが、追加で適用される", func(t *testing.T) {
		pool := pgtest.NewEmpty(t)
		fsys := fstest.MapFS{"001_create.sql": sqlFile(`CREATE TABLE t (v text);`)}
		if err := migrate.Run(ctx, pool, fsys); err != nil {
			t.Fatal(err)
		}
		fsys["002_insert.sql"] = sqlFile(`INSERT INTO t (v) VALUES ('a');`)
		if err := migrate.Run(ctx, pool, fsys); err != nil {
			t.Fatal(err)
		}
		if n := count(t, pool, `SELECT count(*) FROM t`); n != 1 {
			t.Errorf("002 は 1 回だけ適用されるはず: %d", n)
		}
	})

	t.Run("失敗したマイグレーションは、途中までの変更も記録も残さず、以降も適用しない", func(t *testing.T) {
		pool := pgtest.NewEmpty(t)
		fsys := fstest.MapFS{
			"001_create.sql": sqlFile(`CREATE TABLE t (v text);`),
			"002_broken.sql": sqlFile(`CREATE TABLE half_done (v text); SELECT * FROM no_such_table;`),
			"003_after.sql":  sqlFile(`CREATE TABLE after_broken (v text);`),
		}
		if err := migrate.Run(ctx, pool, fsys); err == nil {
			t.Fatal("エラーになるはず")
		}
		if n := count(t, pool, `SELECT count(*) FROM information_schema.tables WHERE table_name IN ('half_done', 'after_broken')`); n != 0 {
			t.Errorf("失敗したマイグレーションの変更や、以降の適用が残っている: %d", n)
		}
		if n := count(t, pool, `SELECT count(*) FROM event_schema_migrations`); n != 1 {
			t.Errorf("記録は成功した 001 だけのはず: %d", n)
		}
	})

	t.Run("同時に複数のプロセスが実行しても、各マイグレーションは 1 回だけ適用される", func(t *testing.T) {
		pool := pgtest.NewEmpty(t)
		fsys := fstest.MapFS{
			"001_create.sql": sqlFile(`CREATE TABLE t (v text);`),
			"002_insert.sql": sqlFile(`INSERT INTO t (v) VALUES ('a');`),
		}
		const n = 6
		errs := make(chan error, n)
		var wg sync.WaitGroup
		for i := 0; i < n; i++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				errs <- migrate.Run(ctx, pool, fsys)
			}()
		}
		wg.Wait()
		close(errs)
		for err := range errs {
			if err != nil {
				t.Errorf("どれもエラーにならないはず: %v", err)
			}
		}
		if got := count(t, pool, `SELECT count(*) FROM t`); got != 1 {
			t.Errorf("002 は 1 回だけ適用されるはず: %d", got)
		}
	})
}

// 本番のマイグレーションが、イベントと参加者の表だけを、event_ の接頭辞付きで作ること。
func TestRealMigrations(t *testing.T) {
	pool := pgtest.New(t)
	for _, table := range []string{"event_events", "event_participants", "event_default_questions", "event_questions"} {
		q := fmt.Sprintf(`SELECT count(*) FROM information_schema.tables WHERE table_schema = 'public' AND table_name = '%s'`, table)
		if n := count(t, pool, q); n != 1 {
			t.Errorf("%s が作られていない", table)
		}
	}
	// 本体や他のミニアプリの表と名前が衝突しないよう、すべての表が event_ で始まる。
	if n := count(t, pool, `SELECT count(*) FROM information_schema.tables WHERE table_schema = 'public' AND table_name NOT LIKE 'event\_%'`); n != 0 {
		t.Errorf("event_ で始まらない表が %d 個ある", n)
	}
	// LINE グループの URL は、設定しないイベントもあるため、NULL を許す。
	if n := count(t, pool, `SELECT count(*) FROM information_schema.columns WHERE table_name = 'event_events' AND column_name = 'line_group_url' AND is_nullable = 'YES'`); n != 1 {
		t.Error("event_events.line_group_url が、NULL 許容で作られていない")
	}
	// 参加者向けの案内は、イベント全体で共通の自由記述(空でもよい)として持つ。
	if n := count(t, pool, `SELECT count(*) FROM information_schema.columns WHERE table_name = 'event_events' AND column_name = 'participant_notes' AND is_nullable = 'NO'`); n != 1 {
		t.Error("event_events.participant_notes が作られていない")
	}
}
