package auth

import (
	"context"
	"errors"

	"github.com/rs/zerolog"

	"github.com/enoro/eiger-webapp/backend/internal/domain/entity"
	domainrepo "github.com/enoro/eiger-webapp/backend/internal/domain/repository"
	"github.com/enoro/eiger-webapp/backend/pkg/apperrors"
)

// RegisterInput は初期登録フォームから受け取るデータ。
// 本名・学籍番号はフロントエンドから GAS 経由で直接 Sheets に書き込むため含まない。
type RegisterInput struct {
	UserID      string       // JWT から取得した users.id
	DisplayName string       // 部内あだ名（app DB の user_profiles に保存）
	University  string       // 大学（app DB の user_profiles に保存）
	Faculty     string       // 学部（app DB の user_profiles に保存）
	Grade       entity.Grade // 学年（app DB の user_profiles に保存）
}

type RegisterOutput struct {
	Profile *entity.UserProfile
}

// RegisterUseCase は初期登録フォームの送信を受け付けるユースケース。
// user_profiles を作成し、users.is_registered を true に更新する。
// 本名・学籍番号はフロントエンドから GAS 経由で直接 Sheets に書き込むため、このユースケースは関与しない。
type RegisterUseCase struct {
	userRepo        domainrepo.UserRepository
	userProfileRepo domainrepo.UserProfileRepository
	log             zerolog.Logger
}

func NewRegisterUseCase(
	userRepo domainrepo.UserRepository,
	userProfileRepo domainrepo.UserProfileRepository,
	log zerolog.Logger,
) *RegisterUseCase {
	return &RegisterUseCase{
		userRepo:        userRepo,
		userProfileRepo: userProfileRepo,
		log:             log,
	}
}

// Execute は初期登録を完了させる。
// 1. UserProfile を作成する（無ければ）。あだ名だけのプロフィールが既にあれば更新する
// 2. users.is_registered を true にする
// すでに登録が完了している（フラグが true で必須項目も揃っている）場合は apperrors.KindConflict のエラーを返す。
// フラグが true でも必須項目が欠けているユーザーは、ここで補完できる。
func (uc *RegisterUseCase) Execute(ctx context.Context, input RegisterInput) (*RegisterOutput, error) {
	u, err := uc.userRepo.FindByID(ctx, input.UserID)
	if err != nil {
		return nil, err
	}
	existing, err := uc.userProfileRepo.FindByUserID(ctx, input.UserID)
	if err != nil && !errors.Is(err, apperrors.ErrNotFound) {
		return nil, apperrors.Internal("find user profile", err)
	}
	if errors.Is(err, apperrors.ErrNotFound) {
		existing = nil
	}
	if u.IsRegistrationComplete(existing) {
		return nil, apperrors.Conflict(apperrors.CodeAlreadyRegistered, nil)
	}
	profile := buildProfile(input)
	if err := profile.Validate(); err != nil {
		return nil, apperrors.Invalid(apperrors.CodeValidationFailed, err)
	}
	saved, err := uc.saveProfile(ctx, existing, profile)
	if err != nil {
		return nil, err
	}
	if !u.IsRegistered {
		u.IsRegistered = true
		if _, err := uc.userRepo.Update(ctx, u); err != nil {
			return nil, apperrors.Internal("update user", err)
		}
	}
	return &RegisterOutput{Profile: saved}, nil
}

// saveProfile は、プロフィールが既にあれば更新し、無ければ作成する。
func (uc *RegisterUseCase) saveProfile(ctx context.Context, existing, profile *entity.UserProfile) (*entity.UserProfile, error) {
	if existing != nil {
		saved, err := uc.userProfileRepo.Update(ctx, profile)
		if err != nil {
			return nil, apperrors.Internal("update user profile", err)
		}
		return saved, nil
	}
	saved, err := uc.userProfileRepo.Create(ctx, profile)
	if err != nil {
		return nil, apperrors.Internal("create user profile", err)
	}
	return saved, nil
}

// buildProfile は RegisterInput から UserProfile エンティティを生成する。
func buildProfile(input RegisterInput) *entity.UserProfile {
	return &entity.UserProfile{
		UserID:      input.UserID,
		DisplayName: input.DisplayName,
		University:  input.University,
		Faculty:     input.Faculty,
		Grade:       input.Grade,
	}
}
