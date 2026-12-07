package redis

import (
	"fmt"

	"github.com/redis/go-redis/v9"
)

// NewClient はRedis URLからクライアントを生成する。
// url 例: redis://localhost:6379
func NewClient(url string) (*redis.Client, error) {
	opt, err := redis.ParseURL(url)
	if err != nil {
		return nil, fmt.Errorf("parse redis url: %w", err)
	}
	return redis.NewClient(opt), nil
}
