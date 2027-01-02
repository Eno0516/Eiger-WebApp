package auth_test

import (
	"context"
	"errors"
	"testing"

	"github.com/enoro/eiger-webapp/backend/internal/domain/entity"
	domainrepo "github.com/enoro/eiger-webapp/backend/internal/domain/repository"
	"github.com/enoro/eiger-webapp/backend/internal/usecase/auth"
	"github.com/enoro/eiger-webapp/backend/pkg/apperrors"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type mockCircleMemberRepoForRoleUpdate struct {
	findByCircleAndUserFn func(ctx context.Context, circleID, userID string) (*entity.CircleMember, error)
	upsertFn              func(ctx context.Context, member *entity.CircleMember) error
}

func (m *mockCircleMemberRepoForRoleUpdate) Upsert(ctx context.Context, member *entity.CircleMember) error {
	if m.upsertFn != nil {
		return m.upsertFn(ctx, member)
	}
	return nil
}

func (m *mockCircleMemberRepoForRoleUpdate) FindByCircleAndUser(ctx context.Context, circleID, userID string) (*entity.CircleMember, error) {
	if m.findByCircleAndUserFn != nil {
		return m.findByCircleAndUserFn(ctx, circleID, userID)
	}
	return nil, nil
}

func (m *mockCircleMemberRepoForRoleUpdate) FindByCircle(_ context.Context, _ string) ([]*entity.CircleMember, error) {
	panic("not called in these tests")
}

func (m *mockCircleMemberRepoForRoleUpdate) FindByUser(_ context.Context, _ string) ([]*entity.CircleMember, error) {
	panic("not called in these tests")
}

func (m *mockCircleMemberRepoForRoleUpdate) FindAdminsByCircle(_ context.Context, _ string) ([]*entity.CircleMember, error) {
	panic("not called in these tests")
}

func (m *mockCircleMemberRepoForRoleUpdate) Delete(_ context.Context, _, _ string) error {
	panic("not called in these tests")
}

var _ domainrepo.CircleMemberRepository = (*mockCircleMemberRepoForRoleUpdate)(nil)

func TestUpdateCircleMemberRoleUseCase_Execute(t *testing.T) {
	t.Run("正常系", func(t *testing.T) {
		t.Run("メンバーのロールが更新される", func(t *testing.T) {
			// Arrange
			upsertCalled := 0
			repo := &mockCircleMemberRepoForRoleUpdate{
				findByCircleAndUserFn: func(_ context.Context, circleID, userID string) (*entity.CircleMember, error) {
					return &entity.CircleMember{CircleID: circleID, UserID: userID, Role: entity.CircleRoleVisitor}, nil
				},
				upsertFn: func(_ context.Context, member *entity.CircleMember) error {
					upsertCalled++
					assert.Equal(t, entity.CircleRoleMember, member.Role)
					return nil
				},
			}
			uc := auth.NewUpdateCircleMemberRoleUseCase(repo)

			// Act
			err := uc.Execute(context.Background(), auth.UpdateCircleMemberRoleInput{
				CircleID:     "circle-1",
				TargetUserID: "user-1",
				NewRole:      entity.CircleRoleMember,
			})

			// Assert
			require.NoError(t, err)
			assert.Equal(t, 1, upsertCalled)
		})
	})

	t.Run("異常系", func(t *testing.T) {
		t.Run("不正なロールの場合 ErrBadRequest が返る", func(t *testing.T) {
			// Arrange
			repo := &mockCircleMemberRepoForRoleUpdate{}
			uc := auth.NewUpdateCircleMemberRoleUseCase(repo)

			// Act / Assert
			err := uc.Execute(context.Background(), auth.UpdateCircleMemberRoleInput{
				CircleID:     "circle-1",
				TargetUserID: "user-1",
				NewRole:      entity.CircleRole("superuser"),
			})
			require.Error(t, err)
			assert.Equal(t, apperrors.KindInvalid, apperrors.KindOf(err))
		})

		t.Run("メンバーが存在しない場合エラーが返る", func(t *testing.T) {
			// Arrange
			repo := &mockCircleMemberRepoForRoleUpdate{
				findByCircleAndUserFn: func(_ context.Context, _, _ string) (*entity.CircleMember, error) {
					return nil, apperrors.ErrNotFound
				},
			}
			uc := auth.NewUpdateCircleMemberRoleUseCase(repo)

			// Act / Assert
			err := uc.Execute(context.Background(), auth.UpdateCircleMemberRoleInput{
				CircleID:     "circle-1",
				TargetUserID: "missing-user",
				NewRole:      entity.CircleRoleMember,
			})
			require.Error(t, err)
			assert.ErrorIs(t, err, apperrors.ErrNotFound)
		})

		t.Run("Upsert に失敗した場合エラーが返る", func(t *testing.T) {
			// Arrange
			upsertErr := errors.New("upsert failed")
			repo := &mockCircleMemberRepoForRoleUpdate{
				findByCircleAndUserFn: func(_ context.Context, circleID, userID string) (*entity.CircleMember, error) {
					return &entity.CircleMember{CircleID: circleID, UserID: userID, Role: entity.CircleRoleVisitor}, nil
				},
				upsertFn: func(_ context.Context, _ *entity.CircleMember) error {
					return upsertErr
				},
			}
			uc := auth.NewUpdateCircleMemberRoleUseCase(repo)

			// Act / Assert
			err := uc.Execute(context.Background(), auth.UpdateCircleMemberRoleInput{
				CircleID:     "circle-1",
				TargetUserID: "user-1",
				NewRole:      entity.CircleRoleAdmin,
			})
			require.Error(t, err)
			assert.ErrorIs(t, err, upsertErr)
		})
	})
}
