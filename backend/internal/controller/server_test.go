package controller_test

import (
	"bytes"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/rs/zerolog"
	"github.com/stretchr/testify/assert"

	"github.com/enoro/eiger-webapp/backend/internal/controller"
	"github.com/enoro/eiger-webapp/backend/pkg/apperrors"
)

// err を返したときのレスポンスと、記録されたログを返す。
func respond(err error) (*httptest.ResponseRecorder, string) {
	var logs bytes.Buffer
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/v1/circles", nil)
	controller.NewResponseErrorHandler(zerolog.New(&logs))(rec, req, err)
	return rec, logs.String()
}

func TestNewResponseErrorHandler(t *testing.T) {
	t.Run("異常系", func(t *testing.T) {
		t.Run("500になるエラーは、原因とリクエストがエラーレベルで記録される", func(t *testing.T) {
			// Arrange
			err := fmt.Errorf("create circle: %w", errors.New("connection refused"))

			// Act
			rec, logs := respond(err)

			// Assert
			assert.Equal(t, http.StatusInternalServerError, rec.Code)
			assert.Contains(t, logs, `"level":"error"`)
			assert.Contains(t, logs, "create circle: connection refused")
			assert.Contains(t, logs, `"method":"POST"`)
			assert.Contains(t, logs, `"path":"/api/v1/circles"`)
		})

		t.Run("500の応答には、内部の詳細を含めない", func(t *testing.T) {
			// Arrange
			err := apperrors.NewInternal("update user", errors.New("connection refused"))

			// Act
			rec, _ := respond(err)

			// Assert
			assert.NotContains(t, rec.Body.String(), "connection refused")
		})

		t.Run("4XXになるエラーは、情報レベルで記録される", func(t *testing.T) {
			// Arrange
			err := apperrors.NewConflict("already applied", nil)

			// Act
			rec, logs := respond(err)

			// Assert
			assert.Equal(t, http.StatusConflict, rec.Code)
			assert.Contains(t, logs, `"level":"info"`)
			assert.Contains(t, logs, "already applied")
		})
	})
}
