package user_test

import (
	"context"
	"errors"
	"testing"

	"github.com/enoro/eiger-webapp/backend/internal/domain/entity"
	"github.com/enoro/eiger-webapp/backend/internal/usecase/user"
	"github.com/enoro/eiger-webapp/backend/pkg/apperrors"
	"github.com/rs/zerolog"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func existingUserRepo() *mockUserRepo {
	return &mockUserRepo{
		findByIDFn: func(_ context.Context, id string) (*entity.User, error) {
			return &entity.User{ID: id, LineUserID: "line-user-1"}, nil
		},
	}
}

func TestUpdateDisplayNameUseCase_Execute(t *testing.T) {
	t.Run("正常系", func(t *testing.T) {
		t.Run("プロフィールがあれば、表示名を更新して保存する", func(t *testing.T) {
			// Arrange
			profiles := &mockProfileRepo{profiles: map[string]*entity.UserProfile{
				"user-1": {UserID: "user-1", DisplayName: "へんこうまえ", University: "A大学"},
			}}
			uc := user.NewUpdateDisplayNameUseCase(existingUserRepo(), profiles, zerolog.Nop())

			// Act
			out, err := uc.Execute(context.Background(), user.UpdateDisplayNameInput{UserID: "user-1", DisplayName: "あたらしい"})

			// Assert
			require.NoError(t, err)
			assert.Equal(t, "あたらしい", out.DisplayName)
			require.Len(t, profiles.updated, 1)
			assert.Equal(t, "あたらしい", profiles.updated[0].DisplayName)
			assert.Equal(t, "A大学", profiles.updated[0].University, "表示名以外は変えない")
		})

		t.Run("プロフィールがまだ無ければ、表示名だけで作成する", func(t *testing.T) {
			// Arrange
			profiles := &mockProfileRepo{}
			uc := user.NewUpdateDisplayNameUseCase(existingUserRepo(), profiles, zerolog.Nop())

			// Act
			out, err := uc.Execute(context.Background(), user.UpdateDisplayNameInput{UserID: "user-1", DisplayName: "はじめて"})

			// Assert
			require.NoError(t, err)
			assert.Equal(t, "はじめて", out.DisplayName)
			require.Len(t, profiles.created, 1)
			assert.Equal(t, "user-1", profiles.created[0].UserID)
		})
	})

	t.Run("異常系", func(t *testing.T) {
		t.Run("ユーザーが存在しない場合 ErrNotFound が返る", func(t *testing.T) {
			// Arrange
			users := &mockUserRepo{findByIDFn: func(_ context.Context, _ string) (*entity.User, error) { return nil, apperrors.ErrNotFound }}
			uc := user.NewUpdateDisplayNameUseCase(users, &mockProfileRepo{}, zerolog.Nop())

			// Act
			out, err := uc.Execute(context.Background(), user.UpdateDisplayNameInput{UserID: "missing", DisplayName: "あだな"})

			// Assert
			require.Error(t, err)
			assert.Nil(t, out)
			assert.ErrorIs(t, err, apperrors.ErrNotFound)
		})

		t.Run("表示名が空の場合 400 が返り、保存しない", func(t *testing.T) {
			// Arrange
			profiles := &mockProfileRepo{}
			uc := user.NewUpdateDisplayNameUseCase(existingUserRepo(), profiles, zerolog.Nop())

			// Act
			out, err := uc.Execute(context.Background(), user.UpdateDisplayNameInput{UserID: "user-1", DisplayName: "  "})

			// Assert
			require.Error(t, err)
			assert.Nil(t, out)
			assert.Equal(t, apperrors.KindInvalid, apperrors.KindOf(err))
			assert.Empty(t, profiles.created)
			assert.Empty(t, profiles.updated)
		})

		t.Run("あだ名がひらがな 6 文字以内でない場合 400 が返り、保存しない", func(t *testing.T) {
			for _, name := range []string{"山田", "タロウ", "ななもじもじもじ", "taro"} {
				// Arrange
				profiles := &mockProfileRepo{}
				uc := user.NewUpdateDisplayNameUseCase(existingUserRepo(), profiles, zerolog.Nop())

				// Act
				out, err := uc.Execute(context.Background(), user.UpdateDisplayNameInput{UserID: "user-1", DisplayName: name})

				// Assert
				require.Error(t, err, name)
				assert.Nil(t, out)
				assert.Equal(t, apperrors.KindInvalid, apperrors.KindOf(err), name)
				assert.Empty(t, profiles.created)
				assert.Empty(t, profiles.updated)
			}
		})

		t.Run("更新に失敗した場合リポジトリエラーが返る", func(t *testing.T) {
			// Arrange
			updateErr := errors.New("db update failed")
			profiles := &mockProfileRepo{
				profiles:  map[string]*entity.UserProfile{"user-1": {UserID: "user-1", DisplayName: "へんこうまえ"}},
				updateErr: updateErr,
			}
			uc := user.NewUpdateDisplayNameUseCase(existingUserRepo(), profiles, zerolog.Nop())

			// Act
			out, err := uc.Execute(context.Background(), user.UpdateDisplayNameInput{UserID: "user-1", DisplayName: "あたらしい"})

			// Assert
			require.Error(t, err)
			assert.Nil(t, out)
			assert.ErrorIs(t, err, updateErr)
		})
	})
}
