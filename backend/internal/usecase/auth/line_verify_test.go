package auth_test

import (
	"context"
	"errors"
	"testing"

	"github.com/enoro/eiger-webapp/backend/internal/usecase/auth"
	"github.com/enoro/eiger-webapp/backend/pkg/apperrors"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type mockLINEIDTokenVerifier struct {
	verifyFn func(ctx context.Context, idToken string) (string, error)
}

func (m *mockLINEIDTokenVerifier) Verify(ctx context.Context, idToken string) (string, error) {
	if m.verifyFn != nil {
		return m.verifyFn(ctx, idToken)
	}
	return "", nil
}

var _ auth.LINEIDTokenVerifier = (*mockLINEIDTokenVerifier)(nil)

func TestLineVerifyUseCase_Execute(t *testing.T) {
	t.Run("正常系", func(t *testing.T) {
		t.Run("有効な ID トークンの場合 LineUserID が返る", func(t *testing.T) {
			// Arrange
			verifier := &mockLINEIDTokenVerifier{
				verifyFn: func(_ context.Context, idToken string) (string, error) {
					assert.Equal(t, "valid-token", idToken)
					return "line-user-123", nil
				},
			}
			uc := auth.NewLineVerifyUseCase(verifier)

			// Act
			ctx := context.Background()
			input := auth.LineVerifyInput{IDToken: "valid-token"}
			out, err := uc.Execute(ctx, input)

			// Assert
			require.NoError(t, err)
			require.NotNil(t, out)
			assert.Equal(t, "line-user-123", out.LineUserID)
		})
	})

	t.Run("異常系", func(t *testing.T) {
		t.Run("無効な ID トークンの場合 401 エラーが返る", func(t *testing.T) {
			// Arrange
			verifyErr := errors.New("token invalid")
			verifier := &mockLINEIDTokenVerifier{
				verifyFn: func(_ context.Context, _ string) (string, error) {
					return "", verifyErr
				},
			}
			uc := auth.NewLineVerifyUseCase(verifier)

			// Act / Assert
			out, err := uc.Execute(context.Background(), auth.LineVerifyInput{IDToken: "invalid-token"})
			require.Error(t, err)
			assert.Nil(t, out)
			assert.Equal(t, apperrors.KindUnauthorized, apperrors.KindOf(err))
			assert.Equal(t, apperrors.CodeInvalidIDToken, apperrors.CodeOf(err))
			assert.ErrorIs(t, err, verifyErr)
		})
	})
}
