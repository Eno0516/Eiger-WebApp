package redis_test

import (
	"context"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	redisinfra "github.com/enoro/eiger-webapp/backend/internal/infrastructure/redis"
)

func newTokenBlacklistRepositoryForTest(t *testing.T) (*redisinfra.TokenBlacklistRepository, *miniredis.Miniredis) {
	t.Helper()

	mr, err := miniredis.Run()
	require.NoError(t, err)
	t.Cleanup(func() {
		mr.Close()
	})

	client := redis.NewClient(&redis.Options{Addr: mr.Addr()})
	t.Cleanup(func() {
		require.NoError(t, client.Close())
	})

	repo := redisinfra.NewTokenBlacklistRepository(client)
	return repo, mr
}

func TestTokenBlacklistRepository_Add(t *testing.T) {
	t.Run("正常系", func(t *testing.T) {
		t.Run("jtiがプレフィックス付きキーで保存される", func(t *testing.T) {
			// Arrange
			repo, mr := newTokenBlacklistRepositoryForTest(t)
			ctx := context.Background()
			jti := "test-jti"

			// Act
			err := repo.Add(ctx, jti, time.Minute)

			// Assert
			require.NoError(t, err)
			assert.True(t, mr.Exists("blacklist:"+jti))
		})

		t.Run("指定したTTLが設定される", func(t *testing.T) {
			// Arrange
			repo, mr := newTokenBlacklistRepositoryForTest(t)
			ctx := context.Background()
			jti := "ttl-jti"
			ttl := 2 * time.Minute

			// Act
			err := repo.Add(ctx, jti, ttl)

			// Assert
			require.NoError(t, err)
			assert.Equal(t, ttl, mr.TTL("blacklist:"+jti))
		})
	})

	t.Run("異常系", func(t *testing.T) {
		t.Run("Redisに接続できない場合エラーを返す", func(t *testing.T) {
			// Arrange
			repo, mr := newTokenBlacklistRepositoryForTest(t)
			ctx := context.Background()
			mr.Close()

			// Act
			err := repo.Add(ctx, "test-jti", time.Minute)

			// Assert
			require.Error(t, err)
		})
	})
}

func TestTokenBlacklistRepository_IsBlacklisted(t *testing.T) {
	t.Run("正常系", func(t *testing.T) {
		t.Run("登録済みのjtiはtrueを返す", func(t *testing.T) {
			// Arrange
			repo, mr := newTokenBlacklistRepositoryForTest(t)
			ctx := context.Background()
			jti := "test-jti"
			require.NoError(t, mr.Set("blacklist:"+jti, "1"))

			// Act
			blacklisted, err := repo.IsBlacklisted(ctx, jti)

			// Assert
			require.NoError(t, err)
			assert.True(t, blacklisted)
		})

		t.Run("未登録のjtiはfalseを返す", func(t *testing.T) {
			// Arrange
			repo, _ := newTokenBlacklistRepositoryForTest(t)
			ctx := context.Background()

			// Act
			blacklisted, err := repo.IsBlacklisted(ctx, "unknown-jti")

			// Assert
			require.NoError(t, err)
			assert.False(t, blacklisted)
		})

		t.Run("TTLが切れたjtiはfalseを返す", func(t *testing.T) {
			// Arrange
			repo, mr := newTokenBlacklistRepositoryForTest(t)
			ctx := context.Background()
			jti := "ttl-jti"
			ttl := time.Minute
			require.NoError(t, mr.Set("blacklist:"+jti, "1"))
			mr.SetTTL("blacklist:"+jti, ttl)
			mr.FastForward(ttl + time.Second)

			// Act
			blacklisted, err := repo.IsBlacklisted(ctx, jti)

			// Assert
			require.NoError(t, err)
			assert.False(t, blacklisted)
		})
	})

	t.Run("異常系", func(t *testing.T) {
		t.Run("Redisに接続できない場合falseとエラーを返す", func(t *testing.T) {
			// Arrange
			repo, mr := newTokenBlacklistRepositoryForTest(t)
			ctx := context.Background()
			mr.Close()

			// Act
			blacklisted, err := repo.IsBlacklisted(ctx, "test-jti")

			// Assert
			require.Error(t, err)
			assert.False(t, blacklisted)
		})
	})
}
