package auth_test

import (
	"context"
	"errors"
	"testing"
	"time"

	domainrepo "github.com/enoro/eiger-webapp/backend/internal/domain/repository"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	authuc "github.com/enoro/eiger-webapp/backend/internal/usecase/auth"
)

type mockTokenBlacklistRepo struct {
	addFn func(ctx context.Context, jti string, ttl time.Duration) error
}

func (m *mockTokenBlacklistRepo) Add(ctx context.Context, jti string, ttl time.Duration) error {
	if m.addFn != nil {
		return m.addFn(ctx, jti, ttl)
	}
	return nil
}

func (m *mockTokenBlacklistRepo) IsBlacklisted(_ context.Context, _ string) (bool, error) {
	panic("not called in these tests")
}

var _ domainrepo.TokenBlacklistRepository = (*mockTokenBlacklistRepo)(nil)

func TestLogoutUseCase_Execute(t *testing.T) {
	t.Run("正常系", func(t *testing.T) {
		t.Run("jti がブラックリストに登録される", func(t *testing.T) {
			// Arrange
			called := 0
			repo := &mockTokenBlacklistRepo{
				addFn: func(_ context.Context, jti string, ttl time.Duration) error {
					called++
					assert.Equal(t, "test-jti", jti)
					assert.Equal(t, time.Hour, ttl)
					return nil
				},
			}
			uc := authuc.NewLogoutUseCase(repo)

			// Act
			err := uc.Execute(context.Background(), authuc.LogoutInput{JTI: "test-jti", TTL: time.Hour})

			// Assert
			require.NoError(t, err)
			assert.Equal(t, 1, called)
		})
	})

	t.Run("異常系", func(t *testing.T) {
		t.Run("ブラックリスト登録に失敗した場合エラーを返す", func(t *testing.T) {
			// Arrange
			addErr := errors.New("redis error")
			repo := &mockTokenBlacklistRepo{
				addFn: func(_ context.Context, _ string, _ time.Duration) error {
					return addErr
				},
			}
			uc := authuc.NewLogoutUseCase(repo)

			// Act
			err := uc.Execute(context.Background(), authuc.LogoutInput{JTI: "test-jti", TTL: time.Hour})

			// Assert
			require.Error(t, err)
			assert.ErrorIs(t, err, addErr)
		})
	})
}
