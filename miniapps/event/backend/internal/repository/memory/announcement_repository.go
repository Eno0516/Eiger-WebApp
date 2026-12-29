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
	// nextAttempt は、これより前は確保できない時刻(確保中のリース兼、再試行の待ち)。無ければ、すぐ確保できる。
	nextAttempt map[string]time.Time
}

func NewAnnouncementRepository() *AnnouncementRepository {
	return &AnnouncementRepository{items: map[string]entity.Announcement{}, nextAttempt: map[string]time.Time{}}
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
	return r.update(id, now, func(a *entity.Announcement) {
		a.ScheduledAt, a.Attempts, a.LastError = at, 0, ""
		delete(r.nextAttempt, a.ID)
	})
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

func (r *AnnouncementRepository) ClaimDue(_ context.Context, now time.Time, retryAfter time.Duration, maxAttempts, limit int) ([]entity.Announcement, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	var due []entity.Announcement
	for _, a := range r.items {
		next, leased := r.nextAttempt[a.ID]
		if a.Status == entity.AnnouncementScheduled && !a.ScheduledAt.After(now) && a.Attempts < maxAttempts && (!leased || !next.After(now)) {
			due = append(due, a)
		}
	}
	sort.Slice(due, func(i, j int) bool {
		if !due[i].ScheduledAt.Equal(due[j].ScheduledAt) {
			return due[i].ScheduledAt.Before(due[j].ScheduledAt)
		}
		return due[i].ID < due[j].ID
	})
	if len(due) > limit {
		due = due[:limit]
	}
	for i := range due {
		due[i].Attempts++
		due[i].UpdatedAt = now
		r.items[due[i].ID] = due[i]
		r.nextAttempt[due[i].ID] = now.Add(retryAfter)
	}
	return due, nil
}

func (r *AnnouncementRepository) MarkSent(_ context.Context, id string, now time.Time) error {
	return r.update(id, now, func(a *entity.Announcement) {
		a.Status = entity.AnnouncementSent
		a.SentAt = &now
	})
}

func (r *AnnouncementRepository) RecordFailure(_ context.Context, id, reason string, giveUp bool, now time.Time) error {
	return r.update(id, now, func(a *entity.Announcement) {
		a.LastError = reason
		if giveUp {
			a.Status = entity.AnnouncementFailed
		}
	})
}
