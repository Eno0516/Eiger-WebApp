package circle_test

import (
	"context"
	"errors"

	"github.com/enoro/eiger-webapp/backend/internal/domain/entity"
	domainrepo "github.com/enoro/eiger-webapp/backend/internal/domain/repository"
	. "github.com/enoro/eiger-webapp/backend/internal/usecase/circle"
	"github.com/enoro/eiger-webapp/backend/pkg/apperrors"
)

// fakeUserRepo は、通知の宛先（LINE のユーザー ID）や、操作した人の特定に使うユーザーの fake。
type fakeUserRepo struct {
	byID       map[string]*entity.User
	byLineUser map[string]*entity.User
}

func newFakeUserRepo(users ...*entity.User) *fakeUserRepo {
	r := &fakeUserRepo{byID: map[string]*entity.User{}, byLineUser: map[string]*entity.User{}}
	for _, u := range users {
		r.byID[u.ID] = u
		r.byLineUser[u.LineUserID] = u
	}
	return r
}

func (r *fakeUserRepo) FindByID(_ context.Context, id string) (*entity.User, error) {
	if u, ok := r.byID[id]; ok {
		return u, nil
	}
	return nil, apperrors.ErrNotFound
}
func (r *fakeUserRepo) FindByLineUserID(_ context.Context, lineUserID string) (*entity.User, error) {
	if u, ok := r.byLineUser[lineUserID]; ok {
		return u, nil
	}
	return nil, apperrors.ErrNotFound
}
func (r *fakeUserRepo) FindAll(context.Context) ([]*entity.User, error) { panic("not called") }
func (r *fakeUserRepo) Create(context.Context, *entity.User) (*entity.User, error) {
	panic("not called")
}
func (r *fakeUserRepo) Update(context.Context, *entity.User) (*entity.User, error) {
	panic("not called")
}
func (r *fakeUserRepo) Delete(context.Context, string) error { panic("not called") }

var _ domainrepo.UserRepository = (*fakeUserRepo)(nil)

// fakeProfileRepo は、通知の文面に出す表示名の fake。
type fakeProfileRepo struct {
	names   map[string]string
	details map[string]entity.UserProfile // 大学・学部・学年（任意）
}

func (r *fakeProfileRepo) FindByUserID(_ context.Context, userID string) (*entity.UserProfile, error) {
	if n, ok := r.names[userID]; ok {
		p := r.details[userID]
		p.UserID, p.DisplayName = userID, n
		return &p, nil
	}
	return nil, apperrors.ErrNotFound
}
func (r *fakeProfileRepo) Create(context.Context, *entity.UserProfile) (*entity.UserProfile, error) {
	panic("not called")
}
func (r *fakeProfileRepo) Update(context.Context, *entity.UserProfile) (*entity.UserProfile, error) {
	panic("not called")
}

var _ domainrepo.UserProfileRepository = (*fakeProfileRepo)(nil)

// fakeNotifier は、通知の依頼を記録する。
type fakeNotifier struct {
	applications []ApplicationNotice
	approvals    []ApprovalNotice
}

func (n *fakeNotifier) NotifyApplication(_ context.Context, notice ApplicationNotice) {
	n.applications = append(n.applications, notice)
}
func (n *fakeNotifier) NotifyApproved(_ context.Context, notice ApprovalNotice) {
	n.approvals = append(n.approvals, notice)
}

var _ MemberNotifier = (*fakeNotifier)(nil)

var errBoom = errors.New("boom")
