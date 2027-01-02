package circle_test

import (
	"context"
	"errors"
	"testing"

	"github.com/enoro/eiger-webapp/backend/internal/domain/entity"
	. "github.com/enoro/eiger-webapp/backend/internal/usecase/circle"
	"github.com/enoro/eiger-webapp/backend/pkg/apperrors"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// NOTE: mockCircleRepo は create_circle_test.go、mockCircleMemberRepo は
// get_circle_members_test.go で定義済み。

func TestApplyCircleUseCase_Execute(t *testing.T) {
	t.Run("正常系", func(t *testing.T) {
		t.Run("visitor としてサークルに追加される", func(t *testing.T) {
			// Arrange
			circleRepo := &mockCircleRepo{
				findByIDFn: func(_ context.Context, id string) (*entity.Circle, error) {
					return &entity.Circle{ID: id, Name: "サークルA"}, nil
				},
			}
			upsertCalled := 0
			memberRepo := &mockCircleMemberRepo{
				upsertFn: func(_ context.Context, member *entity.CircleMember) error {
					upsertCalled++
					assert.Equal(t, "circle-1", member.CircleID)
					assert.Equal(t, "user-1", member.UserID)
					assert.Equal(t, entity.CircleRoleVisitor, member.Role)
					return nil
				},
			}
			uc := NewApplyCircleUseCase(circleRepo, memberRepo, newFakeUserRepo(&entity.User{ID: "user-1", IsRegistered: true}), &fakeProfileRepo{}, &fakeNotifier{})

			// Act
			err := uc.Execute(context.Background(), ApplyCircleInput{CircleID: "circle-1", UserID: "user-1"})

			// Assert
			require.NoError(t, err)
			assert.Equal(t, 1, upsertCalled)
		})
	})

	t.Run("異常系", func(t *testing.T) {
		t.Run("初期登録を終えていない人は申請できず、メンバーも作られない（403）", func(t *testing.T) {
			// Arrange
			circleRepo := &mockCircleRepo{
				findByIDFn: func(_ context.Context, id string) (*entity.Circle, error) {
					return &entity.Circle{ID: id, Name: "サークルA"}, nil
				},
			}
			upserted := 0
			memberRepo := &mockCircleMemberRepo{
				upsertFn: func(_ context.Context, _ *entity.CircleMember) error { upserted++; return nil },
			}
			users := newFakeUserRepo(&entity.User{ID: "user-1", IsRegistered: false})
			uc := NewApplyCircleUseCase(circleRepo, memberRepo, users, &fakeProfileRepo{}, &fakeNotifier{})

			// Act
			err := uc.Execute(context.Background(), ApplyCircleInput{CircleID: "circle-1", UserID: "user-1"})

			// Assert
			require.Error(t, err)
			assert.Equal(t, apperrors.KindForbidden, apperrors.KindOf(err))
			assert.Zero(t, upserted)
		})

		t.Run("サークルが存在しない場合エラーが返る", func(t *testing.T) {
			// Arrange
			circleRepo := &mockCircleRepo{
				findByIDFn: func(_ context.Context, _ string) (*entity.Circle, error) {
					return nil, apperrors.ErrNotFound
				},
			}
			uc := NewApplyCircleUseCase(circleRepo, &mockCircleMemberRepo{}, newFakeUserRepo(&entity.User{ID: "user-1", IsRegistered: true}), &fakeProfileRepo{}, &fakeNotifier{})

			// Act / Assert
			err := uc.Execute(context.Background(), ApplyCircleInput{CircleID: "circle-1", UserID: "user-1"})
			require.Error(t, err)
			assert.ErrorIs(t, err, apperrors.ErrNotFound)
		})

		t.Run("メンバーまたは申請済みの場合 ErrConflict が返る", func(t *testing.T) {
			// Arrange
			circleRepo := &mockCircleRepo{
				findByIDFn: func(_ context.Context, id string) (*entity.Circle, error) {
					return &entity.Circle{ID: id, Name: "サークルA"}, nil
				},
			}
			memberRepo := &mockCircleMemberRepo{
				findByCircleAndUserFn: func(_ context.Context, circleID, userID string) (*entity.CircleMember, error) {
					return &entity.CircleMember{CircleID: circleID, UserID: userID, Role: entity.CircleRoleMember}, nil
				},
			}
			uc := NewApplyCircleUseCase(circleRepo, memberRepo, newFakeUserRepo(&entity.User{ID: "user-1", IsRegistered: true}), &fakeProfileRepo{}, &fakeNotifier{})

			// Act / Assert
			err := uc.Execute(context.Background(), ApplyCircleInput{CircleID: "circle-1", UserID: "user-1"})
			require.Error(t, err)
			assert.Equal(t, apperrors.KindConflict, apperrors.KindOf(err))
		})

		t.Run("Upsert に失敗した場合エラーが返る", func(t *testing.T) {
			// Arrange
			upsertErr := errors.New("upsert failed")
			circleRepo := &mockCircleRepo{
				findByIDFn: func(_ context.Context, id string) (*entity.Circle, error) {
					return &entity.Circle{ID: id, Name: "サークルA"}, nil
				},
			}
			memberRepo := &mockCircleMemberRepo{
				upsertFn: func(_ context.Context, _ *entity.CircleMember) error {
					return upsertErr
				},
			}
			uc := NewApplyCircleUseCase(circleRepo, memberRepo, newFakeUserRepo(&entity.User{ID: "user-1", IsRegistered: true}), &fakeProfileRepo{}, &fakeNotifier{})

			// Act / Assert
			err := uc.Execute(context.Background(), ApplyCircleInput{CircleID: "circle-1", UserID: "user-1"})
			require.Error(t, err)
			assert.ErrorIs(t, err, upsertErr)
		})
	})
}
