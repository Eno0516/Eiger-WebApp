package circle_test

import (
	"context"
	"testing"

	"github.com/enoro/eiger-webapp/backend/internal/domain/entity"
	. "github.com/enoro/eiger-webapp/backend/internal/usecase/circle"
	"github.com/enoro/eiger-webapp/backend/pkg/apperrors"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// 参加申請の通知: 申請が受け付けられたら、サークルの admin 全員に LINE で知らせる。
func TestApplyCircleUseCase_NotifyAdmins(t *testing.T) {
	circleRepo := &mockCircleRepo{
		findByIDFn: func(_ context.Context, id string) (*entity.Circle, error) {
			return &entity.Circle{ID: id, Name: "テニス部"}, nil
		},
	}
	admins := func(ids ...string) *mockCircleMemberRepo {
		return &mockCircleMemberRepo{
			findAdminsByCircleFn: func(_ context.Context, circleID string) ([]*entity.CircleMember, error) {
				var out []*entity.CircleMember
				for _, id := range ids {
					out = append(out, &entity.CircleMember{CircleID: circleID, UserID: id, Role: entity.CircleRoleAdmin})
				}
				return out, nil
			},
			findByCircleAndUserFn: func(_ context.Context, _, _ string) (*entity.CircleMember, error) {
				return nil, apperrors.ErrNotFound // 申請者は、まだ関わりがない
			},
		}
	}
	users := newFakeUserRepo(
		&entity.User{ID: "admin-1", LineUserID: "U-admin-1"},
		&entity.User{ID: "admin-2", LineUserID: "U-admin-2"},
		&entity.User{ID: "applicant", LineUserID: "U-applicant", IsRegistered: true},
	)
	profiles := &fakeProfileRepo{names: map[string]string{"applicant": "たろう"}}

	t.Run("サークルの admin 全員の LINE ID に、サークル名と申請者の名前つきで通知する", func(t *testing.T) {
		// Arrange
		notifier := &fakeNotifier{}
		uc := NewApplyCircleUseCase(circleRepo, admins("admin-1", "admin-2"), users, profiles, notifier)

		// Act
		err := uc.Execute(context.Background(), ApplyCircleInput{CircleID: "c1", UserID: "applicant"})

		// Assert
		require.NoError(t, err)
		require.Len(t, notifier.applications, 1)
		n := notifier.applications[0]
		assert.Equal(t, "c1", n.CircleID)
		assert.Equal(t, "テニス部", n.CircleName)
		assert.Equal(t, "applicant", n.ApplicantUserID)
		assert.Equal(t, "たろう", n.ApplicantName)
		assert.ElementsMatch(t, []string{"U-admin-1", "U-admin-2"}, n.AdminLineUserIDs)
	})

	t.Run("申請者の大学・学部・学年も、通知の内容に含める", func(t *testing.T) {
		// Arrange
		notifier := &fakeNotifier{}
		profiles := &fakeProfileRepo{
			names:   map[string]string{"applicant": "たろう"},
			details: map[string]entity.UserProfile{"applicant": {University: "東京大学", Faculty: "工学部", Grade: entity.GradeB2}},
		}
		uc := NewApplyCircleUseCase(circleRepo, admins("admin-1"), users, profiles, notifier)

		// Act
		err := uc.Execute(context.Background(), ApplyCircleInput{CircleID: "c1", UserID: "applicant"})

		// Assert
		require.NoError(t, err)
		require.Len(t, notifier.applications, 1)
		n := notifier.applications[0]
		assert.Equal(t, "東京大学", n.University)
		assert.Equal(t, "工学部", n.Faculty)
		assert.Equal(t, "B2", n.Grade)
	})

	t.Run("申請者のプロフィールがまだ無くても、名前を仮の呼び方にして通知する", func(t *testing.T) {
		// Arrange
		notifier := &fakeNotifier{}
		uc := NewApplyCircleUseCase(circleRepo, admins("admin-1"), users, &fakeProfileRepo{}, notifier)

		// Act
		err := uc.Execute(context.Background(), ApplyCircleInput{CircleID: "c1", UserID: "applicant"})

		// Assert
		require.NoError(t, err)
		require.Len(t, notifier.applications, 1)
		assert.NotEmpty(t, notifier.applications[0].ApplicantName)
	})

	t.Run("LINE の ID が引けない admin は飛ばし、残りの admin には通知する", func(t *testing.T) {
		// Arrange
		notifier := &fakeNotifier{}
		uc := NewApplyCircleUseCase(circleRepo, admins("admin-1", "unknown-admin"), users, profiles, notifier)

		// Act
		err := uc.Execute(context.Background(), ApplyCircleInput{CircleID: "c1", UserID: "applicant"})

		// Assert
		require.NoError(t, err)
		require.Len(t, notifier.applications, 1)
		assert.Equal(t, []string{"U-admin-1"}, notifier.applications[0].AdminLineUserIDs)
	})

	t.Run("通知できる admin が 1 人もいなければ、通知は依頼しない（申請は成功する）", func(t *testing.T) {
		// Arrange
		notifier := &fakeNotifier{}
		uc := NewApplyCircleUseCase(circleRepo, admins(), users, profiles, notifier)

		// Act
		err := uc.Execute(context.Background(), ApplyCircleInput{CircleID: "c1", UserID: "applicant"})

		// Assert
		require.NoError(t, err)
		assert.Empty(t, notifier.applications)
	})

	t.Run("admin の一覧が取れなくても、申請そのものは成功する", func(t *testing.T) {
		// Arrange
		notifier := &fakeNotifier{}
		memberRepo := admins("admin-1")
		memberRepo.findAdminsByCircleFn = func(_ context.Context, _ string) ([]*entity.CircleMember, error) {
			return nil, errBoom
		}
		uc := NewApplyCircleUseCase(circleRepo, memberRepo, users, profiles, notifier)

		// Act
		err := uc.Execute(context.Background(), ApplyCircleInput{CircleID: "c1", UserID: "applicant"})

		// Assert
		require.NoError(t, err)
		assert.Empty(t, notifier.applications)
	})

	t.Run("すでに申請済み・メンバーで、申請が受け付けられなかったときは、通知しない", func(t *testing.T) {
		// Arrange
		notifier := &fakeNotifier{}
		memberRepo := admins("admin-1")
		memberRepo.findByCircleAndUserFn = func(_ context.Context, c, u string) (*entity.CircleMember, error) {
			return &entity.CircleMember{CircleID: c, UserID: u, Role: entity.CircleRoleVisitor}, nil
		}
		uc := NewApplyCircleUseCase(circleRepo, memberRepo, users, profiles, notifier)

		// Act
		err := uc.Execute(context.Background(), ApplyCircleInput{CircleID: "c1", UserID: "applicant"})

		// Assert
		require.Error(t, err)
		assert.Empty(t, notifier.applications)
	})
}
