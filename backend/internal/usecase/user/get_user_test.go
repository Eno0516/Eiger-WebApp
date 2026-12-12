package user_test

import (
	"context"
	"errors"
	"testing"

	"github.com/enoro/eiger-webapp/backend/internal/domain/entity"
	domainrepo "github.com/enoro/eiger-webapp/backend/internal/domain/repository"
	"github.com/enoro/eiger-webapp/backend/internal/usecase/user"
	"github.com/enoro/eiger-webapp/backend/pkg/apperrors"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type mockUserRepo struct {
	findByIDFn func(ctx context.Context, id string) (*entity.User, error)
	findAllFn  func(ctx context.Context) ([]*entity.User, error)
}

func (m *mockUserRepo) FindByID(ctx context.Context, id string) (*entity.User, error) {
	if m.findByIDFn != nil {
		return m.findByIDFn(ctx, id)
	}
	return nil, nil
}

func (m *mockUserRepo) FindByLineUserID(_ context.Context, _ string) (*entity.User, error) {
	panic("not called in these tests")
}

func (m *mockUserRepo) FindAll(ctx context.Context) ([]*entity.User, error) {
	if m.findAllFn != nil {
		return m.findAllFn(ctx)
	}
	return nil, nil
}

func (m *mockUserRepo) Create(_ context.Context, _ *entity.User) (*entity.User, error) {
	panic("not called in these tests")
}

func (m *mockUserRepo) Update(_ context.Context, _ *entity.User) (*entity.User, error) {
	panic("not called in these tests")
}

func (m *mockUserRepo) Delete(_ context.Context, _ string) error {
	panic("not called in these tests")
}

var _ domainrepo.UserRepository = (*mockUserRepo)(nil)

func TestGetUserUseCase_ExecuteByID(t *testing.T) {
	t.Run("正常系", func(t *testing.T) {
		t.Run("ユーザーが返る", func(t *testing.T) {
			// Arrange
			repo := &mockUserRepo{
				findByIDFn: func(_ context.Context, id string) (*entity.User, error) {
					return &entity.User{ID: id, LineUserID: "line-user-1"}, nil
				},
			}
			uc := user.NewGetUserUseCase(repo, &mockProfileRepo{})

			// Act
			ctx := context.Background()
			out, err := uc.ExecuteByID(ctx, "user-id")

			// Assert
			require.NoError(t, err)
			require.NotNil(t, out)
			assert.Equal(t, "user-id", out.User.ID)
		})
	})

	t.Run("異常系", func(t *testing.T) {
		t.Run("ユーザーが存在しない場合エラーが返る", func(t *testing.T) {
			// Arrange
			repo := &mockUserRepo{
				findByIDFn: func(_ context.Context, _ string) (*entity.User, error) {
					return nil, apperrors.ErrNotFound
				},
			}
			uc := user.NewGetUserUseCase(repo, &mockProfileRepo{})

			// Act / Assert
			out, err := uc.ExecuteByID(context.Background(), "missing-user")
			require.Error(t, err)
			assert.Nil(t, out)
			assert.ErrorIs(t, err, apperrors.ErrNotFound)
		})

		t.Run("リポジトリエラーの場合エラーが返る", func(t *testing.T) {
			// Arrange
			repoErr := errors.New("db unavailable")
			repo := &mockUserRepo{
				findByIDFn: func(_ context.Context, _ string) (*entity.User, error) {
					return nil, repoErr
				},
			}
			uc := user.NewGetUserUseCase(repo, &mockProfileRepo{})

			// Act / Assert
			out, err := uc.ExecuteByID(context.Background(), "user-id")
			require.Error(t, err)
			assert.Nil(t, out)
			assert.ErrorIs(t, err, repoErr)
		})
	})
}

func TestGetUserUseCase_ExecuteAll(t *testing.T) {
	t.Run("正常系", func(t *testing.T) {
		t.Run("ユーザー一覧が返る", func(t *testing.T) {
			// Arrange
			repo := &mockUserRepo{
				findAllFn: func(_ context.Context) ([]*entity.User, error) {
					return []*entity.User{
						{ID: "user-1", LineUserID: "line-1"},
						{ID: "user-2", LineUserID: "line-2"},
					}, nil
				},
			}
			uc := user.NewGetUserUseCase(repo, &mockProfileRepo{})

			// Act
			ctx := context.Background()
			out, err := uc.ExecuteAll(ctx)

			// Assert
			require.NoError(t, err)
			require.NotNil(t, out)
			assert.Len(t, out.Users, 2)
		})
	})

	t.Run("異常系", func(t *testing.T) {
		t.Run("リポジトリエラーの場合エラーが返る", func(t *testing.T) {
			// Arrange
			repoErr := errors.New("db timeout")
			repo := &mockUserRepo{
				findAllFn: func(_ context.Context) ([]*entity.User, error) {
					return nil, repoErr
				},
			}
			uc := user.NewGetUserUseCase(repo, &mockProfileRepo{})

			// Act / Assert
			out, err := uc.ExecuteAll(context.Background())
			require.Error(t, err)
			assert.Nil(t, out)
			assert.ErrorIs(t, err, repoErr)
		})
	})
}

func TestGetUserUseCase_DisplayName(t *testing.T) {
	t.Run("ユーザーの表示名は、プロフィール（user_profiles）の値で返る", func(t *testing.T) {
		// Arrange
		repo := &mockUserRepo{findByIDFn: func(_ context.Context, id string) (*entity.User, error) {
			return &entity.User{ID: id, LineUserID: "line-1"}, nil
		}}
		profiles := &mockProfileRepo{profiles: map[string]*entity.UserProfile{"u1": {UserID: "u1", DisplayName: "たろう"}}}
		uc := user.NewGetUserUseCase(repo, profiles)

		// Act
		out, err := uc.ExecuteByID(context.Background(), "u1")

		// Assert
		require.NoError(t, err)
		assert.Equal(t, "たろう", out.User.DisplayName)
	})

	t.Run("プロフィールがまだ無いユーザーは、表示名が空のまま返る（エラーにしない）", func(t *testing.T) {
		// Arrange
		repo := &mockUserRepo{findByIDFn: func(_ context.Context, id string) (*entity.User, error) {
			return &entity.User{ID: id, LineUserID: "line-1"}, nil
		}}
		uc := user.NewGetUserUseCase(repo, &mockProfileRepo{})

		// Act
		out, err := uc.ExecuteByID(context.Background(), "u1")

		// Assert
		require.NoError(t, err)
		assert.Empty(t, out.User.DisplayName)
	})

	t.Run("一覧でも、各ユーザーの表示名がプロフィールの値で返る", func(t *testing.T) {
		// Arrange
		repo := &mockUserRepo{findAllFn: func(_ context.Context) ([]*entity.User, error) {
			return []*entity.User{{ID: "u1", LineUserID: "l1"}, {ID: "u2", LineUserID: "l2"}}, nil
		}}
		profiles := &mockProfileRepo{profiles: map[string]*entity.UserProfile{"u1": {UserID: "u1", DisplayName: "たろう"}}}
		uc := user.NewGetUserUseCase(repo, profiles)

		// Act
		out, err := uc.ExecuteAll(context.Background())

		// Assert
		require.NoError(t, err)
		require.Len(t, out.Users, 2)
		assert.Equal(t, "たろう", out.Users[0].DisplayName)
		assert.Empty(t, out.Users[1].DisplayName)
	})

	t.Run("プロフィールの取得に失敗したらエラーを返す", func(t *testing.T) {
		// Arrange
		repo := &mockUserRepo{findByIDFn: func(_ context.Context, id string) (*entity.User, error) {
			return &entity.User{ID: id}, nil
		}}
		uc := user.NewGetUserUseCase(repo, &mockProfileRepo{findErr: errors.New("db down")})

		// Act
		_, err := uc.ExecuteByID(context.Background(), "u1")

		// Assert
		assert.Error(t, err)
	})
}
