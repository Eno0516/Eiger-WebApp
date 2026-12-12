package user

import (
	"context"
	"errors"
	"fmt"

	"github.com/enoro/eiger-webapp/backend/internal/domain/entity"
	domainrepo "github.com/enoro/eiger-webapp/backend/internal/domain/repository"
	"github.com/enoro/eiger-webapp/backend/pkg/apperrors"
)

type GetUserOutput struct {
	User *entity.User
}

type GetUsersOutput struct {
	Users []*entity.User
}

// GetUserUseCase はユーザーを取得する。
// 表示名は users ではなく user_profiles が持つため、プロフィールから合成して返す。
type GetUserUseCase struct {
	repo        domainrepo.UserRepository
	profileRepo domainrepo.UserProfileRepository
}

func NewGetUserUseCase(repo domainrepo.UserRepository, profileRepo domainrepo.UserProfileRepository) *GetUserUseCase {
	return &GetUserUseCase{repo: repo, profileRepo: profileRepo}
}

func (uc *GetUserUseCase) ExecuteByID(ctx context.Context, id string) (*GetUserOutput, error) {
	user, err := uc.repo.FindByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("find user: %w", err)
	}
	withName, err := uc.withDisplayName(ctx, user)
	if err != nil {
		return nil, err
	}
	return &GetUserOutput{User: withName}, nil
}

func (uc *GetUserUseCase) ExecuteAll(ctx context.Context) (*GetUsersOutput, error) {
	users, err := uc.repo.FindAll(ctx)
	if err != nil {
		return nil, fmt.Errorf("find all users: %w", err)
	}
	result := make([]*entity.User, len(users))
	for i, u := range users {
		withName, err := uc.withDisplayName(ctx, u)
		if err != nil {
			return nil, err
		}
		result[i] = withName
	}
	return &GetUsersOutput{Users: result}, nil
}

// withDisplayName はプロフィールの表示名を載せたコピーを返す。
// プロフィールがまだ無い（初期登録前の）ユーザーは、表示名が空のまま返す。
func (uc *GetUserUseCase) withDisplayName(ctx context.Context, u *entity.User) (*entity.User, error) {
	cp := *u
	profile, err := uc.profileRepo.FindByUserID(ctx, u.ID)
	if err != nil {
		if errors.Is(err, apperrors.ErrNotFound) {
			return &cp, nil
		}
		return nil, fmt.Errorf("find profile: %w", err)
	}
	cp.DisplayName = profile.DisplayName
	return &cp, nil
}
