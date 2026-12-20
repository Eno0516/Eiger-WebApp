// Package membership は、「サークルでの立場」の判定の入口。
// 判定そのものは本体(サークル管理)が持つため、ミニアプリ側は interface だけを定義し、本体が実装を渡す。
package membership

import (
	"context"

	"github.com/enoro/eiger-webapp/miniapps/event/backend/internal/domain"
)

type Directory interface {
	IsMember(ctx context.Context, circleID, memberID string) (bool, error)
	IsAdmin(ctx context.Context, circleID, memberID string) (bool, error)
}

// RequireMember は、memberID が circleID の承認済みメンバーでなければ domain.ErrNotMember を返す。
func RequireMember(ctx context.Context, dir Directory, circleID, memberID string) error {
	ok, err := dir.IsMember(ctx, circleID, memberID)
	if err != nil {
		return err
	}
	if !ok {
		return domain.ErrNotMember
	}
	return nil
}

// RequireAdmin は、memberID が circleID の管理者でなければ domain.ErrNotAdmin を返す。
func RequireAdmin(ctx context.Context, dir Directory, circleID, memberID string) error {
	ok, err := dir.IsAdmin(ctx, circleID, memberID)
	if err != nil {
		return err
	}
	if !ok {
		return domain.ErrNotAdmin
	}
	return nil
}
