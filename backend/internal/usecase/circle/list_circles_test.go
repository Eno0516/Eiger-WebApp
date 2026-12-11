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
			result, err := uc.Execute(context.Background(), ListCirclesInput{})

			// Assert
			require.NoError(t, err)
			require.Len(t, result, 2)
			assert.Equal(t, "c1", result[0].ID)
			assert.Equal(t, "c2", result[1].ID)
		})

		t.Run("system_admin には、フォーム URL とスプレッドシート ID も含めて返る", func(t *testing.T) {
			// Arrange
			uc := NewListCirclesUseCase(&mockCircleRepo{
				findAllFn: func(_ context.Context) ([]*entity.Circle, error) {
					return []*entity.Circle{{ID: "c1", Name: "A", ApplicationFormURL: "https://liff.line.me/x", SpreadsheetID: "sheet-1"}}, nil
				},
			})

			// Act
			result, err := uc.Execute(context.Background(), ListCirclesInput{IsSystemAdmin: true})

			// Assert
			require.NoError(t, err)
			assert.Equal(t, "https://liff.line.me/x", result[0].ApplicationFormURL)
			assert.Equal(t, "sheet-1", result[0].SpreadsheetID)
		})

		t.Run("一般ユーザーには、申込先を選ぶのに要らないフォーム URL とスプレッドシート ID を返さない", func(t *testing.T) {
			// Arrange
			uc := NewListCirclesUseCase(&mockCircleRepo{
				findAllFn: func(_ context.Context) ([]*entity.Circle, error) {
					return []*entity.Circle{{ID: "c1", Name: "A", Description: "説明", ApplicationFormURL: "https://liff.line.me/x", SpreadsheetID: "sheet-1"}}, nil
				},
			})

			// Act
			result, err := uc.Execute(context.Background(), ListCirclesInput{IsSystemAdmin: false})

			// Assert
			require.NoError(t, err)
			assert.Equal(t, "c1", result[0].ID)
			assert.Equal(t, "A", result[0].Name)
			assert.Equal(t, "説明", result[0].Description)
			assert.Empty(t, result[0].ApplicationFormURL)
			assert.Empty(t, result[0].SpreadsheetID)
		})

		t.Run("一般ユーザー向けに隠しても、リポジトリが持つ元のサークルは書き換えない", func(t *testing.T) {
			// Arrange
			stored := &entity.Circle{ID: "c1", Name: "A", SpreadsheetID: "sheet-1"}
			uc := NewListCirclesUseCase(&mockCircleRepo{
				findAllFn: func(_ context.Context) ([]*entity.Circle, error) { return []*entity.Circle{stored}, nil },
			})

			// Act
			_, err := uc.Execute(context.Background(), ListCirclesInput{IsSystemAdmin: false})

			// Assert
			require.NoError(t, err)
			assert.Equal(t, "sheet-1", stored.SpreadsheetID)
		})

		t.Run("サークルが 1 つもないときは空の一覧が返る", func(t *testing.T) {
			// Arrange
			circleRepo := &mockCircleRepo{
				findAllFn: func(_ context.Context) ([]*entity.Circle, error) { return nil, nil },
			}
			uc := NewListCirclesUseCase(circleRepo)

			// Act
			result, err := uc.Execute(context.Background(), ListCirclesInput{})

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
			_, err := uc.Execute(context.Background(), ListCirclesInput{})

			// Assert
			assert.Error(t, err)
		})
	})
}
