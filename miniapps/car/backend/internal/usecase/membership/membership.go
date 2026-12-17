// Package membership は、「サークルのメンバーか」の判定の入口。
// 判定そのものは本体(認証・サークル管理)が持つため、ミニアプリ側は interface だけを定義し、
// 本体が実装を渡す(Register の deps)。
package membership

import (
	"context"

	"github.com/enoro/eiger-webapp/miniapps/car/backend/internal/domain"
)

type Directory interface {
	IsMember(ctx context.Context, circleID, memberID string) (bool, error)
}

// Require は、memberID が circleID のメンバーでなければ domain.ErrNotMember を返す。
func Require(ctx context.Context, dir Directory, circleID, memberID string) error {
	ok, err := dir.IsMember(ctx, circleID, memberID)
	if err != nil {
		return err
	}
	if !ok {
		return domain.ErrNotMember
	}
	return nil
}

// NameResolver は、メンバーの表示名を引く。表示名の管理は本体が持つため、interface だけを定義し、本体が実装を渡す。
// 名前が分からないメンバーは、結果に含めなくてよい。
type NameResolver interface {
	DisplayNames(ctx context.Context, memberIDs []string) (map[string]string, error)
}

// GradeResolver は、メンバーの学年を引く。学年の管理は本体が持つため、interface だけを定義し、本体が実装を渡す。
// 学年が分からないメンバーは、結果に含めなくてよい。
type GradeResolver interface {
	Grades(ctx context.Context, memberIDs []string) (map[string]string, error)
}
