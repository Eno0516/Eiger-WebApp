package user_test

import (
	"context"

	"github.com/enoro/eiger-webapp/backend/internal/domain/entity"
	domainrepo "github.com/enoro/eiger-webapp/backend/internal/domain/repository"
	"github.com/enoro/eiger-webapp/backend/pkg/apperrors"
)

// mockProfileRepo は user_profiles の fake。profiles に userID → プロフィールを入れておく。
type mockProfileRepo struct {
	profiles  map[string]*entity.UserProfile
	created   []*entity.UserProfile
	updated   []*entity.UserProfile
	findErr   error
	createErr error
	updateErr error
}

func (m *mockProfileRepo) FindByUserID(_ context.Context, userID string) (*entity.UserProfile, error) {
	if m.findErr != nil {
		return nil, m.findErr
	}
	if p, ok := m.profiles[userID]; ok {
		cp := *p
		return &cp, nil
	}
	return nil, apperrors.ErrNotFound
}

func (m *mockProfileRepo) Create(_ context.Context, p *entity.UserProfile) (*entity.UserProfile, error) {
	if m.createErr != nil {
		return nil, m.createErr
	}
	m.created = append(m.created, p)
	return p, nil
}

func (m *mockProfileRepo) Update(_ context.Context, p *entity.UserProfile) (*entity.UserProfile, error) {
	if m.updateErr != nil {
		return nil, m.updateErr
	}
	m.updated = append(m.updated, p)
	return p, nil
}

var _ domainrepo.UserProfileRepository = (*mockProfileRepo)(nil)
