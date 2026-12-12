package circle

import (
	"context"
	"errors"

	"github.com/enoro/eiger-webapp/backend/internal/domain/entity"
	domainrepo "github.com/enoro/eiger-webapp/backend/internal/domain/repository"
	"github.com/enoro/eiger-webapp/backend/pkg/apperrors"
)

// ErrAlreadyHandled は、申請がすでに処理済み（承認済みなど）であることを表す。
var ErrAlreadyHandled = apperrors.NewConflict("application already handled", nil)

type ApproveFromLineInput struct {
	ActorLineUserID string // ボタンを押した人の LINE ユーザー ID
	CircleID        string
	ApplicantUserID string
}

type ApproveFromLineOutput struct {
	CircleName    string
	ApplicantName string
}

// ApproveFromLineUseCase は LINE の「承認する」ボタンからの承認を扱う。
// 押した人がそのサークルの admin（またはシステム管理者）のときだけ承認する。
type ApproveFromLineUseCase struct {
	userRepo         domainrepo.UserRepository
	profileRepo      domainrepo.UserProfileRepository
	circleRepo       domainrepo.CircleRepository
	circleMemberRepo domainrepo.CircleMemberRepository
	approve          *ApproveMemberUseCase
}

func NewApproveFromLineUseCase(
	userRepo domainrepo.UserRepository,
	profileRepo domainrepo.UserProfileRepository,
	circleRepo domainrepo.CircleRepository,
	circleMemberRepo domainrepo.CircleMemberRepository,
	approve *ApproveMemberUseCase,
) *ApproveFromLineUseCase {
	return &ApproveFromLineUseCase{
		userRepo: userRepo, profileRepo: profileRepo, circleRepo: circleRepo,
		circleMemberRepo: circleMemberRepo, approve: approve,
	}
}

func (uc *ApproveFromLineUseCase) Execute(ctx context.Context, in ApproveFromLineInput) (*ApproveFromLineOutput, error) {
	actor, err := uc.userRepo.FindByLineUserID(ctx, in.ActorLineUserID)
	if errors.Is(err, apperrors.ErrNotFound) {
		return nil, apperrors.NewForbidden("not a registered user", nil)
	}
	if err != nil {
		return nil, err
	}
	if !actor.IsSystemAdmin {
		m, err := uc.circleMemberRepo.FindByCircleAndUser(ctx, in.CircleID, actor.ID)
		if err != nil && !errors.Is(err, apperrors.ErrNotFound) {
			return nil, err
		}
		if m == nil || m.Role != entity.CircleRoleAdmin {
			return nil, apperrors.NewForbidden("only circle admins can approve", nil)
		}
	}
	circle, err := uc.circleRepo.FindByID(ctx, in.CircleID)
	if err != nil {
		return nil, err
	}
	target, err := uc.circleMemberRepo.FindByCircleAndUser(ctx, in.CircleID, in.ApplicantUserID)
	if err != nil {
		return nil, err
	}
	if target.Role != entity.CircleRoleVisitor {
		return nil, ErrAlreadyHandled
	}
	if err := uc.approve.Execute(ctx, ApproveMemberInput{CircleID: in.CircleID, TargetUserID: in.ApplicantUserID}); err != nil {
		return nil, err
	}
	return &ApproveFromLineOutput{
		CircleName:    circle.Name,
		ApplicantName: displayNameOf(ctx, uc.profileRepo, in.ApplicantUserID),
	}, nil
}
