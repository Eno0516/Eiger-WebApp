package circle_test

import (
	"context"
	"testing"

	"github.com/enoro/eiger-webapp/backend/internal/domain/entity"
	. "github.com/enoro/eiger-webapp/backend/internal/usecase/circle"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// 承認の通知: 参加が承認されたら、申請した本人に LINE で知らせる。
func TestApproveMemberUseCase_NotifyApplicant(t *testing.T) {
	circleRepo := &mockCircleRepo{
		findByIDFn: func(_ context.Context, id string) (*entity.Circle, error) {
			return &entity.Circle{ID: id, Name: "テニス部"}, nil
		},
	}
	visitorRepo := func() *mockCircleMemberRepo {
		return &mockCircleMemberRepo{
			findByCircleAndUserFn: func(_ context.Context, c, u string) (*entity.CircleMember, error) {
				return &entity.CircleMember{CircleID: c, UserID: u, Role: entity.CircleRoleVisitor}, nil
			},
		}
	}
	users := newFakeUserRepo(&entity.User{ID: "applicant", LineUserID: "U-applicant"})

	t.Run("承認すると、申請した本人の LINE ID に、サークル名つきで通知する", func(t *testing.T) {
		// Arrange
		notifier := &fakeNotifier{}
		uc := NewApproveMemberUseCase(visitorRepo(), circleRepo, users, notifier)

		// Act
		err := uc.Execute(context.Background(), ApproveMemberInput{CircleID: "c1", TargetUserID: "applicant"})

		// Assert
		require.NoError(t, err)
		require.Len(t, notifier.approvals, 1)
		assert.Equal(t, "テニス部", notifier.approvals[0].CircleName)
		assert.Equal(t, "U-applicant", notifier.approvals[0].ApplicantLineUserID)
	})

	t.Run("本人の LINE ID が引けなくても、承認そのものは成功する（通知はしない）", func(t *testing.T) {
		// Arrange
		notifier := &fakeNotifier{}
		uc := NewApproveMemberUseCase(visitorRepo(), circleRepo, newFakeUserRepo(), notifier)

		// Act
		err := uc.Execute(context.Background(), ApproveMemberInput{CircleID: "c1", TargetUserID: "applicant"})

		// Assert
		require.NoError(t, err)
		assert.Empty(t, notifier.approvals)
	})

	t.Run("サークルが引けなくても、承認そのものは成功する（通知はしない）", func(t *testing.T) {
		// Arrange
		notifier := &fakeNotifier{}
		broken := &mockCircleRepo{findByIDFn: func(_ context.Context, _ string) (*entity.Circle, error) { return nil, errBoom }}
		uc := NewApproveMemberUseCase(visitorRepo(), broken, users, notifier)

		// Act
		err := uc.Execute(context.Background(), ApproveMemberInput{CircleID: "c1", TargetUserID: "applicant"})

		// Assert
		require.NoError(t, err)
		assert.Empty(t, notifier.approvals)
	})

	t.Run("申請中（visitor）でない人の承認は失敗し、通知もしない", func(t *testing.T) {
		// Arrange
		notifier := &fakeNotifier{}
		memberRepo := &mockCircleMemberRepo{
			findByCircleAndUserFn: func(_ context.Context, c, u string) (*entity.CircleMember, error) {
				return &entity.CircleMember{CircleID: c, UserID: u, Role: entity.CircleRoleMember}, nil
			},
		}
		uc := NewApproveMemberUseCase(memberRepo, circleRepo, users, notifier)

		// Act
		err := uc.Execute(context.Background(), ApproveMemberInput{CircleID: "c1", TargetUserID: "applicant"})

		// Assert
		require.Error(t, err)
		assert.Empty(t, notifier.approvals)
	})
}
