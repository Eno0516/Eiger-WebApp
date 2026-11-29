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

type mockUserRepoForGetOrCreate struct {
	findByLineUserIDFn func(ctx context.Context, lineUserID string) (*entity.User, error)
	createFn           func(ctx context.Context, user *entity.User) (*entity.User, error)
}

func (m *mockUserRepoForGetOrCreate) FindByID(_ context.Context, _ string) (*entity.User, error) {
	panic("not called in these tests")
}

func (m *mockUserRepoForGetOrCreate) FindByLineUserID(ctx context.Context, lineUserID string) (*entity.User, error) {
	if m.findByLineUserIDFn != nil {
		return m.findByLineUserIDFn(ctx, lineUserID)
	}
	return nil, nil
}

func (m *mockUserRepoForGetOrCreate) FindAll(_ context.Context) ([]*entity.User, error) {
	panic("not called in these tests")
}

func (m *mockUserRepoForGetOrCreate) Create(ctx context.Context, user *entity.User) (*entity.User, error) {
	if m.createFn != nil {
		return m.createFn(ctx, user)
	}
	return user, nil
}

func (m *mockUserRepoForGetOrCreate) Update(_ context.Context, _ *entity.User) (*entity.User, error) {
	panic("not called in these tests")
}

func (m *mockUserRepoForGetOrCreate) Delete(_ context.Context, _ string) error {
	panic("not called in these tests")
}

var _ domainrepo.UserRepository = (*mockUserRepoForGetOrCreate)(nil)

func TestGetOrCreateUserUseCase_Execute(t *testing.T) {
	t.Run("正常系", func(t *testing.T) {
		t.Run("既存ユーザーの場合 IsNewUser=false で返る", func(t *testing.T) {
			// Arrange
			repo := &mockUserRepoForGetOrCreate{
				findByLineUserIDFn: func(_ context.Context, lineUserID string) (*entity.User, error) {
					return &entity.User{ID: "user-1", LineUserID: lineUserID}, nil
				},
			}
			uc := user.NewGetOrCreateUserUseCase(repo, zerolog.Nop())

			// Act
			out, err := uc.Execute(context.Background(), user.GetOrCreateUserInput{LineUserID: "line-user-123"})

			// Assert
			require.NoError(t, err)
			require.NotNil(t, out)
			assert.False(t, out.IsNewUser)
			assert.Equal(t, "line-user-123", out.User.LineUserID)
		})

		t.Run("新規ユーザーの場合 Create して IsNewUser=true で返る", func(t *testing.T) {
			// Arrange
			repo := &mockUserRepoForGetOrCreate{
				findByLineUserIDFn: func(_ context.Context, _ string) (*entity.User, error) {
					return nil, apperrors.ErrNotFound
				},
				createFn: func(_ context.Context, user *entity.User) (*entity.User, error) {
					return &entity.User{ID: "user-2", LineUserID: user.LineUserID}, nil
				},
			}
			uc := user.NewGetOrCreateUserUseCase(repo, zerolog.Nop())

			// Act / Assert
			out, err := uc.Execute(context.Background(), user.GetOrCreateUserInput{LineUserID: "line-user-999"})
			require.NoError(t, err)
			require.NotNil(t, out)
			assert.True(t, out.IsNewUser)
			assert.Equal(t, "line-user-999", out.User.LineUserID)
		})
	})

	t.Run("異常系", func(t *testing.T) {
		t.Run("FindByLineUserID で予期しないエラーが起きた場合エラーが返る", func(t *testing.T) {
			// Arrange
			repoErr := errors.New("db timeout")
			repo := &mockUserRepoForGetOrCreate{
				findByLineUserIDFn: func(_ context.Context, _ string) (*entity.User, error) {
					return nil, repoErr
				},
			}
			uc := user.NewGetOrCreateUserUseCase(repo, zerolog.Nop())

			// Act / Assert
			out, err := uc.Execute(context.Background(), user.GetOrCreateUserInput{LineUserID: "line-user-err"})
			require.Error(t, err)
			assert.Nil(t, out)
			assert.ErrorIs(t, err, repoErr)
		})
	})
}
