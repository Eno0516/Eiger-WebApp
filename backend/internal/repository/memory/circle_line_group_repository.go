package memory

import (
	"context"
	"sync"

	domainrepo "github.com/enoro/eiger-webapp/backend/internal/domain/repository"
	"github.com/enoro/eiger-webapp/backend/pkg/apperrors"
)

var _ domainrepo.CircleLineGroupRepository = (*CircleLineGroupRepository)(nil)

type CircleLineGroupRepository struct {
	mu       sync.RWMutex
	byCircle map[string]string // circleID → groupID
}

func NewCircleLineGroupRepository() *CircleLineGroupRepository {
	return &CircleLineGroupRepository{byCircle: map[string]string{}}
}

func (r *CircleLineGroupRepository) Link(_ context.Context, circleID, groupID string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	for c, g := range r.byCircle {
		if g == groupID && c != circleID {
			return apperrors.NewConflict("line group already linked", nil)
		}
	}
	r.byCircle[circleID] = groupID
	return nil
}

func (r *CircleLineGroupRepository) FindGroupID(_ context.Context, circleID string) (string, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	g, ok := r.byCircle[circleID]
	if !ok {
		return "", apperrors.ErrNotFound
	}
	return g, nil
}

func (r *CircleLineGroupRepository) FindCircleIDByGroup(_ context.Context, groupID string) (string, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	for c, g := range r.byCircle {
		if g == groupID {
			return c, nil
		}
	}
	return "", apperrors.ErrNotFound
}
