package memory

import (
	"context"
	"sort"
	"sync"
	"time"

	"github.com/enoro/eiger-webapp/miniapps/event/backend/internal/domain"
	"github.com/enoro/eiger-webapp/miniapps/event/backend/internal/domain/entity"
)

type AnnouncementRepository struct {
	mu    sync.Mutex
	items map[string]entity.Announcement
}

func NewAnnouncementRepository() *AnnouncementRepository {
	return &AnnouncementRepository{items: map[string]entity.Announcement{}}
}

func (r *AnnouncementRepository) Create(_ context.Context, a entity.Announcement) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.items[a.ID] = a
	return nil
}

func (r *AnnouncementRepository) FindByID(_ context.Context, id string) (entity.Announcement, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	a, ok := r.items[id]
	if !ok {
		return entity.Announcement{}, domain.ErrNotFound
	}
	return a, nil
}

func (r *AnnouncementRepository) ListByEvent(_ context.Context, eventID string) ([]entity.Announcement, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	var out []entity.Announcement
	for _, a := range r.items {
		if a.EventID == eventID {
			out = append(out, a)
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if !out[i].ScheduledAt.Equal(out[j].ScheduledAt) {
			return out[i].ScheduledAt.Before(out[j].ScheduledAt)
		}
		return out[i].ID < out[j].ID
	})
	return out, nil
}

func (r *AnnouncementRepository) update(id string, now time.Time, change func(*entity.Announcement)) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	a, ok := r.items[id]
	if !ok {
		return domain.ErrNotFound
	}
	if a.Status != entity.AnnouncementScheduled {
		return domain.ErrNotScheduled
	}
	change(&a)
	a.UpdatedAt = now
	r.items[id] = a
	return nil
}

func (r *AnnouncementRepository) Reschedule(_ context.Context, id string, at, now time.Time) error {
	return r.update(id, now, func(a *entity.Announcement) { a.ScheduledAt = at })
}

func (r *AnnouncementRepository) Cancel(_ context.Context, id string, now time.Time) error {
	return r.update(id, now, func(a *entity.Announcement) { a.Status = entity.AnnouncementCancelled })
}

// ForceStatus は、状態を直接変える。送信を行う機能(スケジューラ)ができるまでの、テスト用。
func (r *AnnouncementRepository) ForceStatus(id string, s entity.AnnouncementStatus) {
	r.mu.Lock()
	defer r.mu.Unlock()
	a := r.items[id]
	a.Status = s
	r.items[id] = a
}
