package auth_test

import (
	"context"
	"errors"
	"testing"

	"github.com/enoro/eiger-webapp/backend/internal/usecase/auth"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type mockJWTGenerator struct {
	generateFn func(userID string, isSystemAdmin bool) (string, error)
}

func (m *mockJWTGenerator) Generate(userID string, isSystemAdmin bool) (string, error) {
	if m.generateFn != nil {
		return m.generateFn(userID, isSystemAdmin)
	}
	return "", nil
}

var _ auth.JWTGenerator = (*mockJWTGenerator)(nil)

func TestIssueTokenUseCase_Execute(t *testing.T) {
	t.Run("正常系", func(t *testing.T) {
		t.Run("JWT トークンが返る", func(t *testing.T) {
			// Arrange
			jwtGen := &mockJWTGenerator{
				generateFn: func(userID string, isSystemAdmin bool) (string, error) {
					assert.Equal(t, "user-1", userID)
					assert.False(t, isSystemAdmin)
					return "jwt-token", nil
				},
			}
			uc := auth.NewIssueTokenUseCase(jwtGen)

			// Act
			ctx := context.Background()
			input := auth.IssueTokenInput{UserID: "user-1", IsSystemAdmin: false}
			out, err := uc.Execute(ctx, input)

			// Assert
			require.NoError(t, err)
			require.NotNil(t, out)
			assert.Equal(t, "jwt-token", out.Token)
		})
	})

	t.Run("異常系", func(t *testing.T) {
		t.Run("トークン生成に失敗した場合エラーが伝播する", func(t *testing.T) {
			// Arrange
			genErr := errors.New("sign failed")
			jwtGen := &mockJWTGenerator{
				generateFn: func(_ string, _ bool) (string, error) {
					return "", genErr
				},
			}
			uc := auth.NewIssueTokenUseCase(jwtGen)

			// Act / Assert
			out, err := uc.Execute(context.Background(), auth.IssueTokenInput{UserID: "user-1"})
			require.Error(t, err)
			assert.Nil(t, out)
			assert.ErrorIs(t, err, genErr)
		})
	})
}
