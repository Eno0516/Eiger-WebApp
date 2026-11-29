package repository

import (
	"context"
	"time"
)

// TokenBlacklistRepository はログアウト済みJWTのjtiを管理する。
// 実装はRedisを使い、TTLでエントリが自動消滅する。
type TokenBlacklistRepository interface {
	// Add はjtiをブラックリストに追加する。ttlにはJWTの残存有効期限を指定する。
	Add(ctx context.Context, jti string, ttl time.Duration) error
	// IsBlacklisted はjtiがブラックリストに存在するか確認する。
	IsBlacklisted(ctx context.Context, jti string) (bool, error)
}
