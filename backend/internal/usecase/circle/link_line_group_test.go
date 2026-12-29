package circle_test

import (
	"context"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/enoro/eiger-webapp/backend/internal/domain/entity"
	memrepo "github.com/enoro/eiger-webapp/backend/internal/repository/memory"
	. "github.com/enoro/eiger-webapp/backend/internal/usecase/circle"
	"github.com/enoro/eiger-webapp/backend/pkg/apperrors"
)

// LINE グループとサークルの紐づけ: そのサークルの admin が、グループの中で「連携」と送ったときだけ紐づく。
func TestLinkLineGroupUseCase_Execute(t *testing.T) {
	ctx := context.Background()
	names := map[string]string{"c-tennis": "テニス部", "c-music": "軽音部", "c-other": "囲碁部"}
	circles := &mockCircleRepo{findByIDFn: func(_ context.Context, id string) (*entity.Circle, error) {
		return &entity.Circle{ID: id, Name: names[id]}, nil
	}}
	users := newFakeUserRepo(
		&entity.User{ID: "admin-1", LineUserID: "U-admin-1"},   // テニス部の admin
		&entity.User{ID: "admin-2", LineUserID: "U-admin-2"},   // テニス部と軽音部の admin
		&entity.User{ID: "member-1", LineUserID: "U-member-1"}, // テニス部の一般メンバー
		&entity.User{ID: "sysadmin", LineUserID: "U-sysadmin", IsSystemAdmin: true},
	)
	roles := map[string]map[string]entity.CircleRole{
		"admin-1":  {"c-tennis": entity.CircleRoleAdmin},
		"admin-2":  {"c-tennis": entity.CircleRoleAdmin, "c-music": entity.CircleRoleAdmin},
		"member-1": {"c-tennis": entity.CircleRoleMember},
	}
	members := &mockCircleMemberRepo{findByUserFn: func(_ context.Context, userID string) ([]*entity.CircleMember, error) {
		var out []*entity.CircleMember
		for c, r := range roles[userID] {
			out = append(out, &entity.CircleMember{CircleID: c, UserID: userID, Role: r})
		}
		return out, nil
	}}
	newUC := func() (*LinkLineGroupUseCase, *memrepo.CircleLineGroupRepository) {
		groups := memrepo.NewCircleLineGroupRepository()
		return NewLinkLineGroupUseCase(users, circles, members, groups), groups
	}

	t.Run("正常系", func(t *testing.T) {
		t.Run("admin が、管理するサークルが 1 つだけなら、名前なしでも、そのサークルとグループが紐づく", func(t *testing.T) {
			uc, groups := newUC()
			out, err := uc.Execute(ctx, LinkLineGroupInput{ActorLineUserID: "U-admin-1", GroupID: "G1"})
			require.NoError(t, err)
			assert.Equal(t, "テニス部", out.CircleName)
			got, err := groups.FindGroupID(ctx, "c-tennis")
			require.NoError(t, err)
			assert.Equal(t, "G1", got)
		})

		t.Run("管理するサークルが複数あるときは、サークル名で選べる", func(t *testing.T) {
			uc, groups := newUC()
			out, err := uc.Execute(ctx, LinkLineGroupInput{ActorLineUserID: "U-admin-2", GroupID: "G1", CircleName: "軽音部"})
			require.NoError(t, err)
			assert.Equal(t, "軽音部", out.CircleName)
			got, _ := groups.FindGroupID(ctx, "c-music")
			assert.Equal(t, "G1", got)
			_, err = groups.FindGroupID(ctx, "c-tennis")
			assert.ErrorIs(t, err, apperrors.ErrNotFound)
		})

		t.Run("同じ組み合わせでもう一度連携しても、成功する(やり直せる)", func(t *testing.T) {
			uc, _ := newUC()
			in := LinkLineGroupInput{ActorLineUserID: "U-admin-1", GroupID: "G1"}
			_, _ = uc.Execute(ctx, in)
			_, err := uc.Execute(ctx, in)
			assert.NoError(t, err)
		})

		t.Run("サークルのグループを別のグループに連携し直すと、新しいグループに置き換わる", func(t *testing.T) {
			uc, groups := newUC()
			_, _ = uc.Execute(ctx, LinkLineGroupInput{ActorLineUserID: "U-admin-1", GroupID: "G1"})
			_, err := uc.Execute(ctx, LinkLineGroupInput{ActorLineUserID: "U-admin-1", GroupID: "G2"})
			require.NoError(t, err)
			got, _ := groups.FindGroupID(ctx, "c-tennis")
			assert.Equal(t, "G2", got)
		})
	})

	t.Run("異常系", func(t *testing.T) {
		t.Run("登録されていない人は、連携できない(403)", func(t *testing.T) {
			uc, _ := newUC()
			_, err := uc.Execute(ctx, LinkLineGroupInput{ActorLineUserID: "U-unknown", GroupID: "G1"})
			assert.Equal(t, http.StatusForbidden, apperrors.HTTPStatusCode(err))
		})

		t.Run("admin でない人(一般メンバー)は、連携できず、何も保存されない(403)", func(t *testing.T) {
			uc, groups := newUC()
			_, err := uc.Execute(ctx, LinkLineGroupInput{ActorLineUserID: "U-member-1", GroupID: "G1", CircleName: "テニス部"})
			assert.Equal(t, http.StatusForbidden, apperrors.HTTPStatusCode(err))
			_, err = groups.FindCircleIDByGroup(ctx, "G1")
			assert.ErrorIs(t, err, apperrors.ErrNotFound)
		})

		t.Run("システム管理者でも、そのサークルの admin でなければ連携できない(403)", func(t *testing.T) {
			uc, _ := newUC()
			_, err := uc.Execute(ctx, LinkLineGroupInput{ActorLineUserID: "U-sysadmin", GroupID: "G1", CircleName: "テニス部"})
			assert.Equal(t, http.StatusForbidden, apperrors.HTTPStatusCode(err))
		})

		t.Run("自分が admin でないサークルの名前を指定しても、連携できない(他のサークルには紐づけられない)", func(t *testing.T) {
			uc, groups := newUC()
			_, err := uc.Execute(ctx, LinkLineGroupInput{ActorLineUserID: "U-admin-1", GroupID: "G1", CircleName: "軽音部"})
			assert.Equal(t, http.StatusNotFound, apperrors.HTTPStatusCode(err))
			_, err = groups.FindCircleIDByGroup(ctx, "G1")
			assert.ErrorIs(t, err, apperrors.ErrNotFound)
		})

		t.Run("管理するサークルが複数あるのに、名前がないと、どれか決められない(400)", func(t *testing.T) {
			uc, _ := newUC()
			_, err := uc.Execute(ctx, LinkLineGroupInput{ActorLineUserID: "U-admin-2", GroupID: "G1"})
			assert.Equal(t, http.StatusBadRequest, apperrors.HTTPStatusCode(err))
		})

		t.Run("すでに別のサークルに連携済みのグループには、連携できない(409)。元の連携は変わらない", func(t *testing.T) {
			uc, groups := newUC()
			_, _ = uc.Execute(ctx, LinkLineGroupInput{ActorLineUserID: "U-admin-1", GroupID: "G1"})
			_, err := uc.Execute(ctx, LinkLineGroupInput{ActorLineUserID: "U-admin-2", GroupID: "G1", CircleName: "軽音部"})
			assert.Equal(t, http.StatusConflict, apperrors.HTTPStatusCode(err))
			got, _ := groups.FindCircleIDByGroup(ctx, "G1")
			assert.Equal(t, "c-tennis", got)
		})
	})
}
