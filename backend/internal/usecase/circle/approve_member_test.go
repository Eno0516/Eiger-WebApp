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

// NOTE: mockCircleMemberRepo は get_circle_members_test.go で定義済み。

func TestApproveMemberUseCase_Execute(t *testing.T) {
	t.Run("正常系", func(t *testing.T) {
		t.Run("visitor が member に昇格する", func(t *testing.T) {
			// Arrange
			upsertCalled := 0
			memberRepo := &mockCircleMemberRepo{
				findByCircleAndUserFn: func(_ context.Context, circleID, userID string) (*entity.CircleMember, error) {
					return &entity.CircleMember{CircleID: circleID, UserID: userID, Role: entity.CircleRoleVisitor}, nil
				},
				upsertFn: func(_ context.Context, member *entity.CircleMember) error {
					upsertCalled++
					assert.Equal(t, entity.CircleRoleMember, member.Role)
					return nil
				},
			}
			uc := NewApproveMemberUseCase(memberRepo, &mockCircleRepo{}, newFakeUserRepo(), &fakeNotifier{})

			// Act
			err := uc.Execute(context.Background(), ApproveMemberInput{CircleID: "circle-1", TargetUserID: "user-1"})

			// Assert
			require.NoError(t, err)
			assert.Equal(t, 1, upsertCalled)
		})
	})

	t.Run("異常系", func(t *testing.T) {
		t.Run("メンバーが存在しない場合エラーが返る", func(t *testing.T) {
			// Arrange
			memberRepo := &mockCircleMemberRepo{
				findByCircleAndUserFn: func(_ context.Context, _, _ string) (*entity.CircleMember, error) {
					return nil, apperrors.ErrNotFound
				},
			}
			uc := NewApproveMemberUseCase(memberRepo, &mockCircleRepo{}, newFakeUserRepo(), &fakeNotifier{})

			// Act / Assert
			err := uc.Execute(context.Background(), ApproveMemberInput{CircleID: "circle-1", TargetUserID: "missing-user"})
			require.Error(t, err)
			assert.ErrorIs(t, err, apperrors.ErrNotFound)
		})

		t.Run("visitor でない場合 ErrBadRequest が返る", func(t *testing.T) {
			// Arrange
			memberRepo := &mockCircleMemberRepo{
				findByCircleAndUserFn: func(_ context.Context, circleID, userID string) (*entity.CircleMember, error) {
					return &entity.CircleMember{CircleID: circleID, UserID: userID, Role: entity.CircleRoleAdmin}, nil
				},
			}
			uc := NewApproveMemberUseCase(memberRepo, &mockCircleRepo{}, newFakeUserRepo(), &fakeNotifier{})

			// Act / Assert
			err := uc.Execute(context.Background(), ApproveMemberInput{CircleID: "circle-1", TargetUserID: "user-1"})
			require.Error(t, err)
			assert.Equal(t, apperrors.KindInvalid, apperrors.KindOf(err))
		})

		t.Run("Upsert に失敗した場合エラーが返る", func(t *testing.T) {
			// Arrange
			upsertErr := errors.New("upsert failed")
			memberRepo := &mockCircleMemberRepo{
				findByCircleAndUserFn: func(_ context.Context, circleID, userID string) (*entity.CircleMember, error) {
					return &entity.CircleMember{CircleID: circleID, UserID: userID, Role: entity.CircleRoleVisitor}, nil
				},
				upsertFn: func(_ context.Context, _ *entity.CircleMember) error {
					return upsertErr
				},
			}
			uc := NewApproveMemberUseCase(memberRepo, &mockCircleRepo{}, newFakeUserRepo(), &fakeNotifier{})

			// Act / Assert
			err := uc.Execute(context.Background(), ApproveMemberInput{CircleID: "circle-1", TargetUserID: "user-1"})
			require.Error(t, err)
			assert.ErrorIs(t, err, upsertErr)
		})
	})
}
