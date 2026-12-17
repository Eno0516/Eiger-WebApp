package entity

import (
	"time"

	"github.com/enoro/eiger-webapp/miniapps/car/backend/internal/domain"
	"github.com/enoro/eiger-webapp/miniapps/car/backend/internal/domain/valueobject"
)

type WaitlistStatus string

const (
	WaitlistWaiting   WaitlistStatus = "waiting"   // キャンセル待ち中
	WaitlistWithdrawn WaitlistStatus = "withdrawn" // 申請した本人が取り下げた
)

// WaitlistEntry は、すでに予約が入っている時間帯への、キャンセル待ちの申請。
// 状態遷移: waiting → withdrawn。
type WaitlistEntry struct {
	ID        string
	CarID     string
	CircleID  string
	MemberID  string
	Period    valueobject.TimeRange
	Status    WaitlistStatus
	CreatedAt time.Time
}

// Withdraw は、キャンセル待ちを取り下げる。申請した本人のみ、キャンセル待ち中の状態でのみ可能。
func (w *WaitlistEntry) Withdraw(by string) error {
	if w.MemberID != by {
		return domain.ErrNotOwner
	}
	if w.Status != WaitlistWaiting {
		return domain.ErrInvalidStatus
	}
	w.Status = WaitlistWithdrawn
	return nil
}

// WaitersToNotifyOnCancel は、予約 cancelled がキャンセルされたときに、「空きが出た」と知らせるキャンセル待ちを返す。
// 対象は、キャンセルされた予約と時間帯が重なる、キャンセル待ち中の申請のうち、
// 希望の時間帯が、ほかの予約(reservations)で一部も押さえられていない(=そのまま予約できる)もの。
// キャンセルした本人の申請は対象にしない。
func WaitersToNotifyOnCancel(cancelled Reservation, waitlist []WaitlistEntry, reservations []Reservation) []WaitlistEntry {
	var out []WaitlistEntry
	for _, w := range waitlist {
		if w.CarID != cancelled.CarID || w.Status != WaitlistWaiting || w.MemberID == cancelled.MemberID || !w.Period.Overlaps(cancelled.Period) {
			continue
		}
		if !occupied(w.CarID, w.Period, reservations, cancelled.ID) {
			out = append(out, w)
		}
	}
	return out
}

// occupied は、車の時間帯 period が、予約(except を除く)で一部でも押さえられているかを返す。
func occupied(carID string, period valueobject.TimeRange, reservations []Reservation, except string) bool {
	for _, r := range reservations {
		if r.ID != except && r.CarID == carID && r.Status.OccupiesCar() && r.Period.Overlaps(period) {
			return true
		}
	}
	return false
}

// NewWaitlistEntry は、キャンセル待ちを申請する。
// reservations には同じ車の既存の予約を、waitlist には同じ車の既存のキャンセル待ちを渡す。
// 成功すると、申請した時間帯を押さえている(先に予約している)予約を、あわせて返す。
func NewWaitlistEntry(
	id string,
	car Car,
	memberID string,
	period valueobject.TimeRange,
	reservations []Reservation,
	waitlist []WaitlistEntry,
	now time.Time,
) (WaitlistEntry, []Reservation, error) {
	if !car.Available {
		return WaitlistEntry{}, nil, domain.ErrCarUnavailable
	}
	if period.Start().Before(now) {
		return WaitlistEntry{}, nil, domain.ErrPastPeriod
	}
	var blocking []Reservation
	for _, r := range reservations {
		if r.CarID == car.ID && r.Status.OccupiesCar() && r.Period.Overlaps(period) {
			if r.MemberID == memberID {
				return WaitlistEntry{}, nil, domain.ErrOwnReservation
			}
			blocking = append(blocking, r)
		}
	}
	if len(blocking) == 0 {
		return WaitlistEntry{}, nil, domain.ErrNoConflict
	}
	for _, w := range waitlist {
		if w.CarID == car.ID && w.MemberID == memberID && w.Status == WaitlistWaiting && w.Period.Overlaps(period) {
			return WaitlistEntry{}, nil, domain.ErrAlreadyWaitlisted
		}
	}
	return WaitlistEntry{
		ID:        id,
		CarID:     car.ID,
		CircleID:  car.CircleID,
		MemberID:  memberID,
		Period:    period,
		Status:    WaitlistWaiting,
		CreatedAt: now,
	}, blocking, nil
}
