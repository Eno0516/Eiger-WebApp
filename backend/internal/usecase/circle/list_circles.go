package circle

import (
	"context"
	"fmt"

	"github.com/enoro/eiger-webapp/backend/internal/domain/entity"
	domainrepo "github.com/enoro/eiger-webapp/backend/internal/domain/repository"
)

// ListCirclesUseCase はサークル一覧を取得する。
// 参加前のユーザーが申込先を選べるよう、呼び出した人の権限や所属に依らず全サークルを返す。
type ListCirclesUseCase struct {
	circleRepo domainrepo.CircleRepository
}

func NewListCirclesUseCase(circleRepo domainrepo.CircleRepository) *ListCirclesUseCase {
	return &ListCirclesUseCase{circleRepo: circleRepo}
}

// Execute は全サークルを返す。
func (uc *ListCirclesUseCase) Execute(ctx context.Context) ([]*entity.Circle, error) {
	circles, err := uc.circleRepo.FindAll(ctx)
	if err != nil {
		return nil, fmt.Errorf("find all circles: %w", err)
	}
	return circles, nil
}
