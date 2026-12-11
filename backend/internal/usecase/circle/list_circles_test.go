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

func TestListCirclesUseCase_Execute(t *testing.T) {
	t.Run("正常系", func(t *testing.T) {
		t.Run("全サークルが返る（呼び出した人の権限や所属に依らない）", func(t *testing.T) {
			// Arrange
			circleRepo := &mockCircleRepo{
				findAllFn: func(_ context.Context) ([]*entity.Circle, error) {
					return []*entity.Circle{
						{ID: "c1", Name: "サークルA"},
						{ID: "c2", Name: "サークルB"},
					}, nil
				},
			}
			uc := NewListCirclesUseCase(circleRepo)

			// Act
			result, err := uc.Execute(context.Background())

			// Assert
			require.NoError(t, err)
			require.Len(t, result, 2)
			assert.Equal(t, "c1", result[0].ID)
			assert.Equal(t, "c2", result[1].ID)
		})

		t.Run("サークルが 1 つもないときは空の一覧が返る", func(t *testing.T) {
			// Arrange
			circleRepo := &mockCircleRepo{
				findAllFn: func(_ context.Context) ([]*entity.Circle, error) { return nil, nil },
			}
			uc := NewListCirclesUseCase(circleRepo)

			// Act
			result, err := uc.Execute(context.Background())

			// Assert
			require.NoError(t, err)
			assert.Empty(t, result)
		})
	})

	t.Run("異常系", func(t *testing.T) {
		t.Run("取得に失敗したらエラーを返す", func(t *testing.T) {
			// Arrange
			circleRepo := &mockCircleRepo{
				findAllFn: func(_ context.Context) ([]*entity.Circle, error) { return nil, errors.New("db down") },
			}
			uc := NewListCirclesUseCase(circleRepo)

			// Act
			_, err := uc.Execute(context.Background())

			// Assert
			assert.Error(t, err)
		})
	})
}
