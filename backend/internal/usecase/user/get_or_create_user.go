package user

import (
	"context"
	"errors"
	"fmt"

	"github.com/rs/zerolog"

	"github.com/enoro/eiger-webapp/backend/internal/domain/entity"
	domainrepo "github.com/enoro/eiger-webapp/backend/internal/domain/repository"
	"github.com/enoro/eiger-webapp/backend/pkg/apperrors"
)

type GetOrCreateUserInput struct {
	LineUserID string
}

type GetOrCreateUserOutput struct {
	User      *entity.User
	IsNewUser bool
}

// GetOrCreateUserUseCase は LINE ユーザーIDからユーザーを取得、または新規作成する。
// 初回 LINE ログイン時にユーザーレコードのみを作成する。
// UserProfile（display_name 等）は /auth/signup（RegisterUseCase）で別途作成する。
type GetOrCreateUserUseCase struct {
	userRepo domainrepo.UserRepository
	log      zerolog.Logger
}

func NewGetOrCreateUserUseCase(userRepo domainrepo.UserRepository, log zerolog.Logger) *GetOrCreateUserUseCase {
	return &GetOrCreateUserUseCase{userRepo: userRepo, log: log}
}

func (uc *GetOrCreateUserUseCase) Execute(ctx context.Context, input GetOrCreateUserInput) (*GetOrCreateUserOutput, error) {
	u, err := uc.userRepo.FindByLineUserID(ctx, input.LineUserID)
	if err != nil {
		if !errors.Is(err, apperrors.ErrNotFound) {
			return nil, err
		}
		uc.log.Info().Str("line_user_id", input.LineUserID).Msg("初回ログイン: ユーザーを新規作成します")
		u, err = uc.userRepo.Create(ctx, &entity.User{LineUserID: input.LineUserID})
		if err != nil {
			return nil, fmt.Errorf("create user: %w", err)
		}
		return &GetOrCreateUserOutput{User: u, IsNewUser: true}, nil
	}
	return &GetOrCreateUserOutput{User: u, IsNewUser: false}, nil
}
