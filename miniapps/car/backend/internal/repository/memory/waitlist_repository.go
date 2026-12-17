package memory

import (
	"context"
	"sort"
	"sync"

	"github.com/enoro/eiger-webapp/miniapps/car/backend/internal/domain"
	"github.com/enoro/eiger-webapp/miniapps/car/backend/internal/domain/entity"
	"github.com/enoro/eiger-webapp/miniapps/car/backend/internal/domain/valueobject"
)

type WaitlistRepository struct {
	mu    sync.RWMutex
	items map[string]entity.WaitlistEntry
}

func NewWaitlistRepository() *WaitlistRepository {
	return &WaitlistRepository{items: map[string]entity.WaitlistEntry{}}
}

func (r *WaitlistRepository) Save(_ context.Context, w entity.WaitlistEntry) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.items[w.ID] = w
	return nil
}

func (r *WaitlistRepository) FindByID(_ context.Context, id string) (entity.WaitlistEntry, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	w, ok := r.items[id]
	if !ok {
		return entity.WaitlistEntry{}, domain.ErrNotFound
	}
	return w, nil
}

// ListByCarInRange は、条件に合うキャンセル待ちを、申請の早い順(同時刻は ID 順)で返す。
func (r *WaitlistRepository) ListByCarInRange(_ context.Context, carID string, period valueobject.TimeRange) ([]entity.WaitlistEntry, error) {
	out := r.list(func(w entity.WaitlistEntry) bool { return w.CarID == carID && w.Period.Overlaps(period) })
	sort.Slice(out, func(i, j int) bool {
		if !out[i].CreatedAt.Equal(out[j].CreatedAt) {
			return out[i].CreatedAt.Before(out[j].CreatedAt)
		}
		return out[i].ID < out[j].ID
	})
	return out, nil
}

// ListByMember は、メンバーのキャンセル待ちを、希望の開始の早い順(同時刻は ID 順)で返す。
func (r *WaitlistRepository) ListByMember(_ context.Context, circleID, memberID string) ([]entity.WaitlistEntry, error) {
	out := r.list(func(w entity.WaitlistEntry) bool { return w.CircleID == circleID && w.MemberID == memberID })
	sort.Slice(out, func(i, j int) bool {
		if !out[i].Period.Start().Equal(out[j].Period.Start()) {
			return out[i].Period.Start().Before(out[j].Period.Start())
		}
		return out[i].ID < out[j].ID
	})
	return out, nil
}

func (r *WaitlistRepository) list(match func(entity.WaitlistEntry) bool) []entity.WaitlistEntry {
	r.mu.RLock()
	defer r.mu.RUnlock()
	var out []entity.WaitlistEntry
	for _, w := range r.items {
		if match(w) {
			out = append(out, w)
		}
	}
	return out
}
