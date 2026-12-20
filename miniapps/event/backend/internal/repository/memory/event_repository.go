// Package memory は、repository の in-memory 実装。テストと、DB なしの開発用。
package memory

import (
	"context"
	"sort"
	"sync"

	"github.com/enoro/eiger-webapp/miniapps/event/backend/internal/domain"
	"github.com/enoro/eiger-webapp/miniapps/event/backend/internal/domain/entity"
)

type EventRepository struct {
	mu    sync.RWMutex
	items map[string]entity.Event
}

func NewEventRepository() *EventRepository {
	return &EventRepository{items: map[string]entity.Event{}}
}

func (r *EventRepository) Save(_ context.Context, e entity.Event) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if old, ok := r.items[e.ID]; ok {
		e.CircleID, e.CreatedAt = old.CircleID, old.CreatedAt
	}
	r.items[e.ID] = e
	return nil
}

func (r *EventRepository) FindByID(_ context.Context, id string) (entity.Event, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	e, ok := r.items[id]
	if !ok {
		return entity.Event{}, domain.ErrNotFound
	}
	return e, nil
}

func (r *EventRepository) ListByCircle(_ context.Context, circleID string) ([]entity.Event, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	var out []entity.Event
	for _, e := range r.items {
		if e.CircleID == circleID {
			out = append(out, e)
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if !out[i].Date.Equal(out[j].Date) {
			return out[i].Date.After(out[j].Date)
		}
		return out[i].ID < out[j].ID
	})
	return out, nil
}
