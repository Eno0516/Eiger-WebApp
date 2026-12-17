package event_test

import (
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"strings"
	"testing"
)

// ミニアプリは本体の内部に触れない。本体(github.com/enoro/eiger-webapp/backend)を、どこからも import しない。
// 本体から受け取るものは、Deps の interface だけ。
func Testミニアプリは本体のbackendをimportしない(t *testing.T) {
	const core = "github.com/enoro/eiger-webapp/backend"
	fset := token.NewFileSet()
	err := filepath.WalkDir(".", func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(path, ".go") {
			return err
		}
		f, err := parser.ParseFile(fset, path, nil, parser.ImportsOnly)
		if err != nil {
			return err
		}
		for _, imp := range f.Imports {
			p := strings.Trim(imp.Path.Value, `"`)
			if p == core || strings.HasPrefix(p, core+"/") {
				t.Errorf("%s が本体を import している: %s", path, p)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
