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

type UpdateDisplayNameInput struct {
	UserID      string
	DisplayName string
}

type UpdateDisplayNameOutput struct {
	UserID      string
	DisplayName string
}

// UpdateDisplayNameUseCase は表示名を更新する。
// 表示名は users ではなく user_profiles が持つ。プロフィールがまだ無ければ、表示名だけで作成する。
type UpdateDisplayNameUseCase struct {
	userRepo    domainrepo.UserRepository
	profileRepo domainrepo.UserProfileRepository
	log         zerolog.Logger
}

func NewUpdateDisplayNameUseCase(
	userRepo domainrepo.UserRepository,
	profileRepo domainrepo.UserProfileRepository,
	log zerolog.Logger,
) *UpdateDisplayNameUseCase {
	return &UpdateDisplayNameUseCase{userRepo: userRepo, profileRepo: profileRepo, log: log}
}

// Execute は表示名を保存して、保存後の値を返す。
func (uc *UpdateDisplayNameUseCase) Execute(ctx context.Context, input UpdateDisplayNameInput) (*UpdateDisplayNameOutput, error) {
	if err := entity.ValidateDisplayName(input.DisplayName); err != nil {
		return nil, apperrors.Invalid(apperrors.CodeValidationFailed, err)
	}
	if _, err := uc.userRepo.FindByID(ctx, input.UserID); err != nil {
		return nil, err
	}

	profile, err := uc.profileRepo.FindByUserID(ctx, input.UserID)
	switch {
	case errors.Is(err, apperrors.ErrNotFound):
		created, err := uc.profileRepo.Create(ctx, &entity.UserProfile{UserID: input.UserID, DisplayName: input.DisplayName})
		if err != nil {
			return nil, fmt.Errorf("create profile: %w", err)
		}
		return &UpdateDisplayNameOutput{UserID: created.UserID, DisplayName: created.DisplayName}, nil
	case err != nil:
		return nil, fmt.Errorf("find profile: %w", err)
	}

	profile.DisplayName = input.DisplayName
	updated, err := uc.profileRepo.Update(ctx, profile)
	if err != nil {
		return nil, fmt.Errorf("update profile: %w", err)
	}
	return &UpdateDisplayNameOutput{UserID: updated.UserID, DisplayName: updated.DisplayName}, nil
}
