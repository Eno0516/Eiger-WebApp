package miniapp_test

import (
	"io/fs"
	"os"
	"regexp"
	"testing"

	carmigrations "github.com/enoro/eiger-webapp/miniapps/car/backend/migrations"
	eventmigrations "github.com/enoro/eiger-webapp/miniapps/event/backend/migrations"
)

var createTable = regexp.MustCompile(`(?im)^\s*CREATE\s+TABLE\s+(?:IF\s+NOT\s+EXISTS\s+)?([a-z_0-9]+)`)

func tablesIn(t *testing.T, fsys fs.FS) map[string]bool {
	t.Helper()
	out := map[string]bool{}
	files, err := fs.Glob(fsys, "*.sql")
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range files {
		b, err := fs.ReadFile(fsys, f)
		if err != nil {
			t.Fatal(err)
		}
		for _, m := range createTable.FindAllStringSubmatch(string(b), -1) {
			out[m[1]] = true
		}
	}
	return out
}

// ミニアプリは、本体と同じ DB を使う。表の名前が本体(旧イベント機能の event_participants など)とぶつかると、
// 起動時のマイグレーションが失敗する。ミニアプリの表が、本体の表の名前と重ならないことを確かめる。
func TestミニアプリのテーブルはCoreのテーブルと名前が重ならない(t *testing.T) {
	core := tablesIn(t, os.DirFS("../infrastructure/database/migrations"))
	if len(core) == 0 {
		t.Fatal("本体のマイグレーションから、表を 1 つも読み取れなかった")
	}
	for name, fsys := range map[string]fs.FS{"car": carmigrations.FS, "event": eventmigrations.FS} {
		for table := range tablesIn(t, fsys) {
			if core[table] {
				t.Errorf("%s ミニアプリの表 %s が、本体の表と名前が重なっている", name, table)
			}
		}
	}
}
