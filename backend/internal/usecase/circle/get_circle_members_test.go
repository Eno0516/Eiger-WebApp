package circle_test

import (
	"context"
	"testing"

	"github.com/enoro/eiger-webapp/backend/internal/domain/entity"
	. "github.com/enoro/eiger-webapp/backend/internal/usecase/circle"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// mockCircleMemberRepo は CircleMemberRepository の最小モック実装。
type mockCircleMemberRepo struct {
	upsertFn              func(ctx context.Context, member *entity.CircleMember) error
	findByCircleAndUserFn func(ctx context.Context, circleID, userID string) (*entity.CircleMember, error)
	findByCircleFn        func(ctx context.Context, circleID string) ([]*entity.CircleMember, error)
	findByUserFn          func(ctx context.Context, userID string) ([]*entity.CircleMember, error)
	findAdminsByCircleFn  func(ctx context.Context, circleID string) ([]*entity.CircleMember, error)
	deleteFn              func(ctx context.Context, circleID, userID string) error
}

func (m *mockCircleMemberRepo) Upsert(ctx context.Context, member *entity.CircleMember) error {
	if m.upsertFn != nil {
		return m.upsertFn(ctx, member)
	}
	return nil
}
func (m *mockCircleMemberRepo) FindByCircleAndUser(ctx context.Context, circleID, userID string) (*entity.CircleMember, error) {
	if m.findByCircleAndUserFn != nil {
		return m.findByCircleAndUserFn(ctx, circleID, userID)
	}
	return nil, nil
}
func (m *mockCircleMemberRepo) FindByCircle(ctx context.Context, circleID string) ([]*entity.CircleMember, error) {
	if m.findByCircleFn != nil {
		return m.findByCircleFn(ctx, circleID)
	}
	return nil, nil
}
func (m *mockCircleMemberRepo) FindByUser(ctx context.Context, userID string) ([]*entity.CircleMember, error) {
	if m.findByUserFn != nil {
		return m.findByUserFn(ctx, userID)
	}
	return nil, nil
}
func (m *mockCircleMemberRepo) FindAdminsByCircle(ctx context.Context, circleID string) ([]*entity.CircleMember, error) {
	if m.findAdminsByCircleFn != nil {
		return m.findAdminsByCircleFn(ctx, circleID)
	}
	return nil, nil
}
func (m *mockCircleMemberRepo) Delete(ctx context.Context, circleID, userID string) error {
	if m.deleteFn != nil {
		return m.deleteFn(ctx, circleID, userID)
	}
	return nil
}

func TestGetCircleMembersUseCase_Execute(t *testing.T) {
	t.Run("正常系", func(t *testing.T) {
		t.Run("メンバー一覧が返る", func(t *testing.T) {
			// Arrange
			expectedMembers := []*entity.CircleMember{
				{CircleID: "c1", UserID: "u1", Role: entity.CircleRoleMember},
				{CircleID: "c1", UserID: "u2", Role: entity.CircleRoleMember},
				{CircleID: "c1", UserID: "u3", Role: entity.CircleRoleAdmin},
			}
			repo := &mockCircleMemberRepo{
				findByCircleFn: func(_ context.Context, _ string) ([]*entity.CircleMember, error) {
					return expectedMembers, nil
				},
			}
			uc := NewGetCircleMembersUseCase(repo)

			// Act
			result, err := uc.Execute(context.Background(), GetCircleMembersInput{CircleID: "c1"})

			// Assert
			require.NoError(t, err)
			assert.Len(t, result, 3)
		})
	})
}
