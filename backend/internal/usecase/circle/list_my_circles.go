package circle

import (
	"context"
	"fmt"

	"github.com/enoro/eiger-webapp/backend/internal/domain/entity"
	domainrepo "github.com/enoro/eiger-webapp/backend/internal/domain/repository"
)

type ListMyCirclesInput struct {
	UserID string
}

// ListMyCirclesUseCase は、ログイン中のユーザーのサークル参加状況を返す。
// 参加申請中（visitor）・参加済み（member）・管理者（admin）のサークルが対象で、関わりのないサークルは含まない。
type ListMyCirclesUseCase struct {
	circleMemberRepo domainrepo.CircleMemberRepository
}

func NewListMyCirclesUseCase(circleMemberRepo domainrepo.CircleMemberRepository) *ListMyCirclesUseCase {
	return &ListMyCirclesUseCase{circleMemberRepo: circleMemberRepo}
}

func (uc *ListMyCirclesUseCase) Execute(ctx context.Context, input ListMyCirclesInput) ([]*entity.CircleMember, error) {
	members, err := uc.circleMemberRepo.FindByUser(ctx, input.UserID)
	if err != nil {
		return nil, fmt.Errorf("find circle members by user: %w", err)
	}
	return members, nil
}
