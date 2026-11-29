package auth

import (
	"context"
	"fmt"
	"time"

	domainrepo "github.com/enoro/eiger-webapp/backend/internal/domain/repository"
)

type LogoutInput struct {
	JTI string
	TTL time.Duration
}

// LogoutUseCase はJWTのjtiをブラックリストに登録してトークンを即時無効化する。
type LogoutUseCase struct {
	blacklist domainrepo.TokenBlacklistRepository
}

func NewLogoutUseCase(blacklist domainrepo.TokenBlacklistRepository) *LogoutUseCase {
	return &LogoutUseCase{blacklist: blacklist}
}

func (uc *LogoutUseCase) Execute(ctx context.Context, input LogoutInput) error {
	if err := uc.blacklist.Add(ctx, input.JTI, input.TTL); err != nil {
		return fmt.Errorf("add to blacklist: %w", err)
	}
	return nil
}
