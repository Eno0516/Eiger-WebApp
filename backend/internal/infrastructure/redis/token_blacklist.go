package redis

import (
	"context"
	"time"

	"github.com/redis/go-redis/v9"
)

const blacklistKeyPrefix = "blacklist:"

// TokenBlacklistRepository はRedisを使ってブラックリストを管理する。
type TokenBlacklistRepository struct {
	client *redis.Client
}

func NewTokenBlacklistRepository(client *redis.Client) *TokenBlacklistRepository {
	return &TokenBlacklistRepository{client: client}
}

// Add はjtiをRedisにTTL付きで保存する。
func (r *TokenBlacklistRepository) Add(ctx context.Context, jti string, ttl time.Duration) error {
	return r.client.Set(ctx, blacklistKeyPrefix+jti, 1, ttl).Err()
}

// IsBlacklisted はjtiがRedisに存在するか確認する。
func (r *TokenBlacklistRepository) IsBlacklisted(ctx context.Context, jti string) (bool, error) {
	count, err := r.client.Exists(ctx, blacklistKeyPrefix+jti).Result()
	if err != nil {
		return false, err
	}

	return count > 0, nil
}
