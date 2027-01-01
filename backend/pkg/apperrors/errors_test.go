package apperrors_test

import (
	"errors"
	"fmt"
	"go/build"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/enoro/eiger-webapp/backend/pkg/apperrors"
)

var cause = errors.New("connection refused")

func TestKindOf(t *testing.T) {
	t.Run("正常系", func(t *testing.T) {
		t.Run("文脈を足して包んでも、種類と原因を取り出せる", func(t *testing.T) {
			// Arrange
			err := fmt.Errorf("apply event: %w", apperrors.Conflict(apperrors.CodeAlreadyApplied, cause))

			// Act
			kind := apperrors.KindOf(err)

			// Assert
			assert.Equal(t, apperrors.KindConflict, kind)
			assert.ErrorIs(t, err, cause)
		})

		t.Run("包まれていないエラーは、種類が分からない", func(t *testing.T) {
			// Act
			kind := apperrors.KindOf(cause)

			// Assert
			assert.Equal(t, apperrors.KindUnknown, kind)
		})
	})
}

func TestCodeOf(t *testing.T) {
	t.Run("正常系", func(t *testing.T) {
		t.Run("文脈を足して包んでも、コードを取り出せる", func(t *testing.T) {
			// Arrange
			err := fmt.Errorf("apply event: %w", apperrors.Conflict(apperrors.CodeAlreadyApplied, cause))

			// Act
			code := apperrors.CodeOf(err)

			// Assert
			assert.Equal(t, apperrors.CodeAlreadyApplied, code)
		})

		t.Run("包まれていないエラーのコードは、INTERNALになる", func(t *testing.T) {
			// Act
			code := apperrors.CodeOf(cause)

			// Assert
			assert.Equal(t, apperrors.CodeInternal, code)
		})
	})
}

func TestInternal(t *testing.T) {
	t.Run("正常系", func(t *testing.T) {
		t.Run("何をしていたかと原因を残した、異常のエラーになる", func(t *testing.T) {
			// Act
			err := apperrors.Internal("update user", cause)

			// Assert
			assert.Equal(t, apperrors.KindInternal, apperrors.KindOf(err))
			assert.EqualError(t, err, "update user: connection refused")
			assert.ErrorIs(t, err, cause)
		})
	})
}

func TestAppError_Error(t *testing.T) {
	t.Run("正常系", func(t *testing.T) {
		t.Run("原因がないエラーの文字列は、コードになる", func(t *testing.T) {
			// Arrange
			err := apperrors.Conflict(apperrors.CodeAlreadyApplied, nil)

			// Act
			message := err.Error()

			// Assert
			assert.Equal(t, "ALREADY_APPLIED", message)
		})
	})
}

// パッケージの依存の向きを確かめる。
func TestPackageImports(t *testing.T) {
	t.Run("正常系", func(t *testing.T) {
		t.Run("HTTPに依存しない", func(t *testing.T) {
			// Act
			pkg, err := build.ImportDir(".", 0)

			// Assert
			assert.NoError(t, err)
			assert.NotContains(t, pkg.Imports, "net/http")
		})
	})
}
