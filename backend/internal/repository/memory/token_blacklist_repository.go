package memory

import (
	"context"
	"sync"
	"time"

	domainrepo "github.com/enoro/eiger-webapp/backend/internal/domain/repository"
)

var _ domainrepo.TokenBlacklistRepository = (*TokenBlacklistRepository)(nil)

// TokenBlacklistRepository はテスト用のメモリ実装。本番は infrastructure/redis を使う。
// Redis の TTL と同じく、ttl を過ぎたエントリはブラックリストに入っていない扱いにする。
type TokenBlacklistRepository struct {
	mu    sync.RWMutex
	store map[string]time.Time // jti → 有効期限
	now   func() time.Time
}

func NewTokenBlacklistRepository() *TokenBlacklistRepository {
	return &TokenBlacklistRepository{store: make(map[string]time.Time), now: time.Now}
}

func (r *TokenBlacklistRepository) Add(_ context.Context, jti string, ttl time.Duration) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.store[jti] = r.now().Add(ttl)
	return nil
}

func (r *TokenBlacklistRepository) IsBlacklisted(_ context.Context, jti string) (bool, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	expiresAt, ok := r.store[jti]
	return ok && r.now().Before(expiresAt), nil
}
