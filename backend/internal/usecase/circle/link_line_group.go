package circle

import (
	"context"
	"errors"
	"strings"

	"github.com/enoro/eiger-webapp/backend/internal/domain/entity"
	domainrepo "github.com/enoro/eiger-webapp/backend/internal/domain/repository"
	"github.com/enoro/eiger-webapp/backend/pkg/apperrors"
)

type LinkLineGroupInput struct {
	ActorLineUserID string // グループの中で「連携」と送った人の LINE ユーザー ID
	GroupID         string // 送られたグループの ID(LINE が署名つきで教えてくれる値)
	CircleName      string // 連携するサークルの名前。空なら、admin のサークルが 1 つのときだけ、それを使う
}

type LinkLineGroupOutput struct {
	CircleID   string
	CircleName string
}

// LinkLineGroupUseCase は、サークルと LINE グループを紐づける(告知をそのグループに送るため)。
// 紐づけられるのは、そのサークルの admin が、そのグループの中で「連携」と送ったときだけ。
// 他のサークルの管理者や、システム管理者であっても、自分が admin でないサークルには紐づけられない。
type LinkLineGroupUseCase struct {
	users   domainrepo.UserRepository
	circles domainrepo.CircleRepository
	members domainrepo.CircleMemberRepository
	groups  domainrepo.CircleLineGroupRepository
}

func NewLinkLineGroupUseCase(users domainrepo.UserRepository, circles domainrepo.CircleRepository, members domainrepo.CircleMemberRepository, groups domainrepo.CircleLineGroupRepository) *LinkLineGroupUseCase {
	return &LinkLineGroupUseCase{users: users, circles: circles, members: members, groups: groups}
}

func (uc *LinkLineGroupUseCase) Execute(ctx context.Context, in LinkLineGroupInput) (*LinkLineGroupOutput, error) {
	actor, err := uc.users.FindByLineUserID(ctx, in.ActorLineUserID)
	if errors.Is(err, apperrors.ErrNotFound) {
		return nil, apperrors.NewForbidden("not a registered user", nil)
	}
	if err != nil {
		return nil, err
	}
	adminCircles, err := uc.adminCircles(ctx, actor.ID)
	if err != nil {
		return nil, err
	}
	if len(adminCircles) == 0 {
		return nil, apperrors.NewForbidden("only circle admins can link a line group", nil)
	}
	target, err := chooseCircle(adminCircles, strings.TrimSpace(in.CircleName))
	if err != nil {
		return nil, err
	}
	if err := uc.groups.Link(ctx, target.ID, in.GroupID); err != nil {
		return nil, err
	}
	return &LinkLineGroupOutput{CircleID: target.ID, CircleName: target.Name}, nil
}

// adminCircles は、その人が admin のサークルを返す。
func (uc *LinkLineGroupUseCase) adminCircles(ctx context.Context, userID string) ([]*entity.Circle, error) {
	memberships, err := uc.members.FindByUser(ctx, userID)
	if err != nil {
		return nil, err
	}
	var out []*entity.Circle
	for _, m := range memberships {
		if m.Role != entity.CircleRoleAdmin {
			continue
		}
		c, err := uc.circles.FindByID(ctx, m.CircleID)
		if err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, nil
}

// chooseCircle は、連携するサークルを決める。名前があれば、その名前の admin のサークル。なければ、admin のサークルが 1 つのときだけ。
func chooseCircle(adminCircles []*entity.Circle, name string) (*entity.Circle, error) {
	if name == "" {
		if len(adminCircles) == 1 {
			return adminCircles[0], nil
		}
		return nil, apperrors.NewBadRequest("circle name is required when you administer several circles", nil)
	}
	for _, c := range adminCircles {
		if c.Name == name {
			return c, nil
		}
	}
	return nil, apperrors.NewNotFound("no such circle among the circles you administer", nil)
}
