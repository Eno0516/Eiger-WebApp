package user_test

import (
	"context"
	"errors"
	"testing"

	"github.com/enoro/eiger-webapp/backend/internal/domain/entity"
	domainrepo "github.com/enoro/eiger-webapp/backend/internal/domain/repository"
	"github.com/enoro/eiger-webapp/backend/internal/usecase/user"
	"github.com/enoro/eiger-webapp/backend/pkg/apperrors"
	"github.com/rs/zerolog"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type mockUserRepoForUpdateDisplayName struct {
	findByIDFn func(ctx context.Context, id string) (*entity.User, error)
	updateFn   func(ctx context.Context, user *entity.User) (*entity.User, error)
}

func (m *mockUserRepoForUpdateDisplayName) FindByID(ctx context.Context, id string) (*entity.User, error) {
	if m.findByIDFn != nil {
		return m.findByIDFn(ctx, id)
	}
	return nil, nil
}

func (m *mockUserRepoForUpdateDisplayName) FindByLineUserID(_ context.Context, _ string) (*entity.User, error) {
	panic("not called in these tests")
}

func (m *mockUserRepoForUpdateDisplayName) FindAll(_ context.Context) ([]*entity.User, error) {
	panic("not called in these tests")
}

func (m *mockUserRepoForUpdateDisplayName) Create(_ context.Context, _ *entity.User) (*entity.User, error) {
	panic("not called in these tests")
}

func (m *mockUserRepoForUpdateDisplayName) Update(ctx context.Context, user *entity.User) (*entity.User, error) {
	if m.updateFn != nil {
		return m.updateFn(ctx, user)
	}
	return user, nil
}

func (m *mockUserRepoForUpdateDisplayName) Delete(_ context.Context, _ string) error {
	panic("not called in these tests")
}

var _ domainrepo.UserRepository = (*mockUserRepoForUpdateDisplayName)(nil)

func TestUpdateDisplayNameUseCase_Execute(t *testing.T) {
	t.Run("正常系", func(t *testing.T) {
		t.Run("display_name が更新される", func(t *testing.T) {
			// Arrange
			repo := &mockUserRepoForUpdateDisplayName{
				findByIDFn: func(_ context.Context, id string) (*entity.User, error) {
					return &entity.User{ID: id, LineUserID: "line-user-1", DisplayName: "変更前"}, nil
				},
				updateFn: func(_ context.Context, u *entity.User) (*entity.User, error) {
					return u, nil
				},
			}
			uc := user.NewUpdateDisplayNameUseCase(repo, zerolog.Nop())

			// Act
			out, err := uc.Execute(context.Background(), user.UpdateDisplayNameInput{UserID: "user-1", DisplayName: "新しいあだ名"})

			// Assert
			require.NoError(t, err)
			require.NotNil(t, out)
			assert.Equal(t, "新しいあだ名", out.DisplayName)
		})
	})

	t.Run("異常系", func(t *testing.T) {
		t.Run("ユーザーが存在しない場合 ErrNotFound が返る", func(t *testing.T) {
			// Arrange
			repo := &mockUserRepoForUpdateDisplayName{
				findByIDFn: func(_ context.Context, _ string) (*entity.User, error) {
					return nil, apperrors.ErrNotFound
				},
			}
			uc := user.NewUpdateDisplayNameUseCase(repo, zerolog.Nop())

			// Act / Assert
			out, err := uc.Execute(context.Background(), user.UpdateDisplayNameInput{UserID: "missing", DisplayName: "新しいあだ名"})
			require.Error(t, err)
			assert.Nil(t, out)
			assert.ErrorIs(t, err, apperrors.ErrNotFound)
		})

		t.Run("DisplayName が空の場合 ErrBadRequest が返る", func(t *testing.T) {
			// Arrange
			updateCalled := 0
			repo := &mockUserRepoForUpdateDisplayName{
				findByIDFn: func(_ context.Context, id string) (*entity.User, error) {
					return &entity.User{ID: id, LineUserID: "line-user-1", DisplayName: "変更前"}, nil
				},
				updateFn: func(_ context.Context, u *entity.User) (*entity.User, error) {
					updateCalled++
					return u, nil
				},
			}
			uc := user.NewUpdateDisplayNameUseCase(repo, zerolog.Nop())

			// Act / Assert
			out, err := uc.Execute(context.Background(), user.UpdateDisplayNameInput{UserID: "user-1", DisplayName: ""})
			require.Error(t, err)
			assert.Nil(t, out)
			assert.Equal(t, 400, apperrors.HTTPStatusCode(err))
			assert.Equal(t, 0, updateCalled)
		})

		t.Run("更新に失敗した場合リポジトリエラーが返る", func(t *testing.T) {
			// Arrange
			updateErr := errors.New("db update failed")
			repo := &mockUserRepoForUpdateDisplayName{
				findByIDFn: func(_ context.Context, id string) (*entity.User, error) {
					return &entity.User{ID: id, LineUserID: "line-user-1", DisplayName: "変更前"}, nil
				},
				updateFn: func(_ context.Context, _ *entity.User) (*entity.User, error) {
					return nil, updateErr
				},
			}
			uc := user.NewUpdateDisplayNameUseCase(repo, zerolog.Nop())

			// Act / Assert
			out, err := uc.Execute(context.Background(), user.UpdateDisplayNameInput{UserID: "user-1", DisplayName: "新しいあだ名"})
			require.Error(t, err)
			assert.Nil(t, out)
			assert.ErrorIs(t, err, updateErr)
		})
	})
}
