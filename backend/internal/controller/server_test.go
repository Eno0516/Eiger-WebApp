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
	t.Run("正常系", func(t *testing.T) {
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
			err := apperrors.Internal("update user", errors.New("connection refused"))

			// Act
			rec, _ := respond(err)

			// Assert
			assert.NotContains(t, rec.Body.String(), "connection refused")
		})

		t.Run("4XXになるエラーは、情報レベルで記録される", func(t *testing.T) {
			// Arrange
			err := apperrors.Conflict(apperrors.CodeAlreadyApplied, nil)

			// Act
			rec, logs := respond(err)

			// Assert
			assert.Equal(t, http.StatusConflict, rec.Code)
			assert.Contains(t, logs, `"level":"info"`)
			assert.Contains(t, logs, `"code":"ALREADY_APPLIED"`)
		})

		// 種類ごとのステータスと文言は、入力値だけが違うため表にする
		cases := []struct {
			name    string
			err     error
			status  int
			message string
		}{
			{"入力の誤りは400", apperrors.Invalid(apperrors.CodeValidationFailed, nil), 400, "validation failed"},
			{"本人確認の失敗は401", apperrors.Unauthorized(apperrors.CodeInvalidIDToken, nil), 401, "invalid id token"},
			{"権限がなければ403", apperrors.Forbidden(apperrors.CodeNotCircleAdmin, nil), 403, "only circle admins can approve"},
			{"対象がなければ404", apperrors.ErrNotFound, 404, "not found"},
			{"状態との矛盾は409", apperrors.Conflict(apperrors.CodeAlreadyRegistered, nil), 409, "already registered"},
			{"システム側の失敗は500", apperrors.Internal("create user", errors.New("x")), 500, "internal server error"},
			{"包まれていないエラーは500", errors.New("x"), 500, "internal server error"},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				// Act
				rec, _ := respond(tc.err)

				// Assert
				assert.Equal(t, tc.status, rec.Code)
				assert.JSONEq(t, `{"error":"`+tc.message+`"}`, rec.Body.String())
			})
		}
	})
}
