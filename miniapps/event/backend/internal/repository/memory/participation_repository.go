package memory

import (
	"context"
	"sort"
	"sync"
	"time"

	"github.com/enoro/eiger-webapp/miniapps/event/backend/internal/domain"
	"github.com/enoro/eiger-webapp/miniapps/event/backend/internal/domain/entity"
)

type ParticipationRepository struct {
	mu    sync.RWMutex
	items map[[2]string]entity.Participation // key: {eventID, userID}
}

func NewParticipationRepository() *ParticipationRepository {
	return &ParticipationRepository{items: map[[2]string]entity.Participation{}}
}

func copyAnswers(a map[string][]string) map[string][]string {
	out := make(map[string][]string, len(a))
	for k, v := range a {
		out[k] = append([]string(nil), v...)
	}
	return out
}

func copyParticipation(p entity.Participation) entity.Participation {
	p.Answers = copyAnswers(p.Answers)
	return p
}

func (r *ParticipationRepository) Create(_ context.Context, p entity.Participation) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	key := [2]string{p.EventID, p.UserID}
	if _, ok := r.items[key]; ok {
		return domain.ErrAlreadyApplied
	}
	r.items[key] = copyParticipation(p)
	return nil
}

func (r *ParticipationRepository) Find(_ context.Context, eventID, userID string) (entity.Participation, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	p, ok := r.items[[2]string{eventID, userID}]
	if !ok {
		return entity.Participation{}, domain.ErrNotFound
	}
	return copyParticipation(p), nil
}

func (r *ParticipationRepository) UpdateAnswers(_ context.Context, eventID, userID string, answers map[string][]string, at time.Time) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	key := [2]string{eventID, userID}
	p, ok := r.items[key]
	if !ok {
		return domain.ErrNotFound
	}
	p.Answers, p.UpdatedAt = copyAnswers(answers), at
	r.items[key] = p
	return nil
}

func (r *ParticipationRepository) UpdateStatuses(_ context.Context, eventID string, userIDs []string, status entity.ParticipationStatus, at time.Time) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, id := range userIDs {
		if _, ok := r.items[[2]string{eventID, id}]; !ok {
			return domain.ErrNotFound
		}
	}
	for _, id := range userIDs {
		key := [2]string{eventID, id}
		p := r.items[key]
		p.Status, p.UpdatedAt = status, at
		r.items[key] = p
	}
	return nil
}

func (r *ParticipationRepository) Delete(_ context.Context, eventID, userID string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.items, [2]string{eventID, userID})
	return nil
}

func (r *ParticipationRepository) ListByEvent(_ context.Context, eventID string) ([]entity.Participation, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := []entity.Participation{}
	for key, p := range r.items {
		if key[0] == eventID {
			out = append(out, copyParticipation(p))
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if !out[i].CreatedAt.Equal(out[j].CreatedAt) {
			return out[i].CreatedAt.Before(out[j].CreatedAt)
		}
		return out[i].UserID < out[j].UserID
	})
	return out, nil
}

func (r *ParticipationRepository) HasApplications(_ context.Context, eventID string) (bool, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	for key := range r.items {
		if key[0] == eventID {
			return true, nil
		}
	}
	return false, nil
}
