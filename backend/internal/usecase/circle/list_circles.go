package circle

import (
	"context"
	"fmt"

	"github.com/enoro/eiger-webapp/backend/internal/domain/entity"
	domainrepo "github.com/enoro/eiger-webapp/backend/internal/domain/repository"
)

type ListCirclesInput struct {
	IsSystemAdmin bool
}

// ListCirclesUseCase はサークル一覧を取得する。
// 参加前のユーザーが申込先を選べるよう、全サークルを返す。
// ただし、フォーム URL とスプレッドシート ID は管理用の情報のため、system_admin にだけ含める。
type ListCirclesUseCase struct {
	circleRepo domainrepo.CircleRepository
}

func NewListCirclesUseCase(circleRepo domainrepo.CircleRepository) *ListCirclesUseCase {
	return &ListCirclesUseCase{circleRepo: circleRepo}
}

// Execute は全サークルを返す。
func (uc *ListCirclesUseCase) Execute(ctx context.Context, input ListCirclesInput) ([]*entity.Circle, error) {
	circles, err := uc.circleRepo.FindAll(ctx)
	if err != nil {
		return nil, fmt.Errorf("find all circles: %w", err)
	}
	if input.IsSystemAdmin {
		return circles, nil
	}
	// リポジトリが持つ元のサークルは書き換えず、コピーから管理用の情報を外す
	public := make([]*entity.Circle, len(circles))
	for i, c := range circles {
		cp := *c
		cp.ApplicationFormURL = ""
		cp.SpreadsheetID = ""
		public[i] = &cp
	}
	return public, nil
}
