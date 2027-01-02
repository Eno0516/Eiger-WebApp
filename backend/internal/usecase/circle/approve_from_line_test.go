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

// LINE の「承認する」ボタンからの承認: 押した人がそのサークルの admin のときだけ承認できる。
func TestApproveFromLineUseCase_Execute(t *testing.T) {
	circleRepo := &mockCircleRepo{
		findByIDFn: func(_ context.Context, id string) (*entity.Circle, error) {
			return &entity.Circle{ID: id, Name: "テニス部"}, nil
		},
	}
	users := newFakeUserRepo(
		&entity.User{ID: "admin-1", LineUserID: "U-admin-1"},
		&entity.User{ID: "stranger", LineUserID: "U-stranger"},
		&entity.User{ID: "sysadmin", LineUserID: "U-sysadmin", IsSystemAdmin: true},
		&entity.User{ID: "applicant", LineUserID: "U-applicant"},
	)
	profiles := &fakeProfileRepo{names: map[string]string{"applicant": "たろう"}}

	// roles: userID → そのサークルでの立場
	newUC := func(roles map[string]entity.CircleRole, upserted *[]*entity.CircleMember) *ApproveFromLineUseCase {
		memberRepo := &mockCircleMemberRepo{
			findByCircleAndUserFn: func(_ context.Context, c, u string) (*entity.CircleMember, error) {
				if r, ok := roles[u]; ok {
					return &entity.CircleMember{CircleID: c, UserID: u, Role: r}, nil
				}
				return nil, apperrors.ErrNotFound
			},
			upsertFn: func(_ context.Context, m *entity.CircleMember) error {
				*upserted = append(*upserted, m)
				return nil
			},
		}
		approve := NewApproveMemberUseCase(memberRepo, circleRepo, users, NopNotifier{})
		return NewApproveFromLineUseCase(users, profiles, circleRepo, memberRepo, approve)
	}
	roles := map[string]entity.CircleRole{"admin-1": entity.CircleRoleAdmin, "applicant": entity.CircleRoleVisitor}

	t.Run("そのサークルの admin が押したら、申請者を承認して、名前とサークル名を返す", func(t *testing.T) {
		// Arrange
		var upserted []*entity.CircleMember
		uc := newUC(roles, &upserted)

		// Act
		out, err := uc.Execute(context.Background(), ApproveFromLineInput{ActorLineUserID: "U-admin-1", CircleID: "c1", ApplicantUserID: "applicant"})

		// Assert
		require.NoError(t, err)
		assert.Equal(t, "たろう", out.ApplicantName)
		assert.Equal(t, "テニス部", out.CircleName)
		require.Len(t, upserted, 1)
		assert.Equal(t, entity.CircleRoleMember, upserted[0].Role)
	})

	t.Run("システム管理者が押した場合も、承認できる", func(t *testing.T) {
		// Arrange
		var upserted []*entity.CircleMember
		uc := newUC(roles, &upserted)

		// Act
		_, err := uc.Execute(context.Background(), ApproveFromLineInput{ActorLineUserID: "U-sysadmin", CircleID: "c1", ApplicantUserID: "applicant"})

		// Assert
		require.NoError(t, err)
		assert.Len(t, upserted, 1)
	})

	t.Run("そのサークルの admin でない人が押しても、承認しない（403）", func(t *testing.T) {
		// Arrange
		var upserted []*entity.CircleMember
		uc := newUC(roles, &upserted)

		// Act
		_, err := uc.Execute(context.Background(), ApproveFromLineInput{ActorLineUserID: "U-stranger", CircleID: "c1", ApplicantUserID: "applicant"})

		// Assert
		require.Error(t, err)
		assert.Equal(t, apperrors.KindForbidden, apperrors.KindOf(err))
		assert.Empty(t, upserted)
	})

	t.Run("そのサークルの一般メンバー（member）が押しても、承認しない（403）", func(t *testing.T) {
		// Arrange
		var upserted []*entity.CircleMember
		uc := newUC(map[string]entity.CircleRole{"stranger": entity.CircleRoleMember, "applicant": entity.CircleRoleVisitor}, &upserted)

		// Act
		_, err := uc.Execute(context.Background(), ApproveFromLineInput{ActorLineUserID: "U-stranger", CircleID: "c1", ApplicantUserID: "applicant"})

		// Assert
		require.Error(t, err)
		assert.Equal(t, apperrors.KindForbidden, apperrors.KindOf(err))
		assert.Empty(t, upserted)
	})

	t.Run("アプリに登録されていない LINE アカウントが押しても、承認しない（403）", func(t *testing.T) {
		// Arrange
		var upserted []*entity.CircleMember
		uc := newUC(roles, &upserted)

		// Act
		_, err := uc.Execute(context.Background(), ApproveFromLineInput{ActorLineUserID: "U-unknown", CircleID: "c1", ApplicantUserID: "applicant"})

		// Assert
		require.Error(t, err)
		assert.Equal(t, apperrors.KindForbidden, apperrors.KindOf(err))
		assert.Empty(t, upserted)
	})

	t.Run("すでに承認済みの人を、もう一度承認しようとしたら、失敗する（二重に承認しない）", func(t *testing.T) {
		// Arrange
		var upserted []*entity.CircleMember
		uc := newUC(map[string]entity.CircleRole{"admin-1": entity.CircleRoleAdmin, "applicant": entity.CircleRoleMember}, &upserted)

		// Act
		_, err := uc.Execute(context.Background(), ApproveFromLineInput{ActorLineUserID: "U-admin-1", CircleID: "c1", ApplicantUserID: "applicant"})

		// Assert
		require.Error(t, err)
		assert.ErrorIs(t, err, ErrAlreadyHandled)
		assert.Empty(t, upserted)
	})
}
