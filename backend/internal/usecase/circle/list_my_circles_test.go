package circle_test

import (
	"context"
	"errors"
	"testing"

	"github.com/enoro/eiger-webapp/backend/internal/domain/entity"
	. "github.com/enoro/eiger-webapp/backend/internal/usecase/circle"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestListMyCirclesUseCase_Execute(t *testing.T) {
	t.Run("正常系", func(t *testing.T) {
		t.Run("自分が関わっているサークルを、立場（申請中・参加済み・管理者）つきで返す", func(t *testing.T) {
			// Arrange
			memberRepo := &mockCircleMemberRepo{
				findByUserFn: func(_ context.Context, userID string) ([]*entity.CircleMember, error) {
					require.Equal(t, "u1", userID)
					return []*entity.CircleMember{
						{CircleID: "c1", UserID: "u1", Role: entity.CircleRoleVisitor},
						{CircleID: "c2", UserID: "u1", Role: entity.CircleRoleMember},
						{CircleID: "c3", UserID: "u1", Role: entity.CircleRoleAdmin},
					}, nil
				},
			}
			uc := NewListMyCirclesUseCase(memberRepo)

			// Act
			result, err := uc.Execute(context.Background(), ListMyCirclesInput{UserID: "u1"})

			// Assert
			require.NoError(t, err)
			require.Len(t, result, 3)
			assert.Equal(t, entity.CircleRoleVisitor, result[0].Role)
			assert.Equal(t, "c2", result[1].CircleID)
			assert.Equal(t, entity.CircleRoleAdmin, result[2].Role)
		})

		t.Run("どのサークルにも関わっていないときは空の一覧を返す", func(t *testing.T) {
			// Arrange
			uc := NewListMyCirclesUseCase(&mockCircleMemberRepo{
				findByUserFn: func(_ context.Context, _ string) ([]*entity.CircleMember, error) { return nil, nil },
			})

			// Act
			result, err := uc.Execute(context.Background(), ListMyCirclesInput{UserID: "u1"})

			// Assert
			require.NoError(t, err)
			assert.Empty(t, result)
		})
	})

	t.Run("異常系", func(t *testing.T) {
		t.Run("取得に失敗したらエラーを返す", func(t *testing.T) {
			// Arrange
			uc := NewListMyCirclesUseCase(&mockCircleMemberRepo{
				findByUserFn: func(_ context.Context, _ string) ([]*entity.CircleMember, error) {
					return nil, errors.New("db down")
				},
			})

			// Act
			_, err := uc.Execute(context.Background(), ListMyCirclesInput{UserID: "u1"})

			// Assert
			assert.Error(t, err)
		})
	})
}
