// Package service は、複数の Entity をまたぐ、ドメインのルールを置く。
// 単体の Entity で完結するルールは entity に、ユースケースの流れ(保存・通知)は usecase に置く。
package service

import (
	"time"

	"github.com/enoro/eiger-webapp/miniapps/car/backend/internal/domain"
	"github.com/enoro/eiger-webapp/miniapps/car/backend/internal/domain/entity"
	"github.com/enoro/eiger-webapp/miniapps/car/backend/internal/domain/valueobject"
)

// BlockingReservations は、車の時間帯 period を押さえている(重なっている)予約を返す。
func BlockingReservations(carID string, period valueobject.TimeRange, reservations []entity.Reservation) []entity.Reservation {
	var out []entity.Reservation
	for _, r := range reservations {
		if r.CarID == carID && r.Status.OccupiesCar() && r.Period.Overlaps(period) {
			out = append(out, r)
		}
	}
	return out
}

// CheckWaitlistApplication は、memberID が車 car の時間帯 period にキャンセル待ちを申請してよいかを判定する。
// blocking は BlockingReservations で求めた、先に予約している予約。waitlist は同じ車の既存のキャンセル待ち。
// 申請してよければ nil を返す。
func CheckWaitlistApplication(
	car entity.Car,
	memberID string,
	period valueobject.TimeRange,
	blocking []entity.Reservation,
	waitlist []entity.WaitlistEntry,
	now time.Time,
) error {
	if !car.Available {
		return domain.ErrCarUnavailable
	}
	if period.Start().Before(now) {
		return domain.ErrPastPeriod
	}
	if len(blocking) == 0 {
		return domain.ErrNoConflict
	}
	for _, r := range blocking {
		if r.MemberID == memberID {
			return domain.ErrOwnReservation
		}
		// 利用中の予約は、すでに始まっていて返却時刻も読めないため、待っても意味がない。
		if r.Status == entity.StatusInUse {
			return domain.ErrReservationInUse
		}
	}
	for _, w := range waitlist {
		if w.CarID == car.ID && w.MemberID == memberID && w.Status == entity.WaitlistWaiting && w.Period.Overlaps(period) {
			return domain.ErrAlreadyWaitlisted
		}
	}
	return nil
}

// WaitersToNotifyOnCancel は、予約 cancelled がキャンセルされたときに、「空きが出た」と知らせるキャンセル待ちを返す。
// 対象は、キャンセルされた予約と時間帯が重なる、キャンセル待ち中の申請のうち、
// 希望の時間帯が、ほかの予約(reservations)で一部も押さえられていない(=そのまま予約できる)もの。
// キャンセルした本人の申請は対象にしない。
func WaitersToNotifyOnCancel(cancelled entity.Reservation, waitlist []entity.WaitlistEntry, reservations []entity.Reservation) []entity.WaitlistEntry {
	var out []entity.WaitlistEntry
	for _, w := range waitlist {
		if w.CarID != cancelled.CarID || w.Status != entity.WaitlistWaiting || w.MemberID == cancelled.MemberID || !w.Period.Overlaps(cancelled.Period) {
			continue
		}
		if !occupied(w.CarID, w.Period, reservations, cancelled.ID) {
			out = append(out, w)
		}
	}
	return out
}

// occupied は、車の時間帯 period が、予約(except を除く)で一部でも押さえられているかを返す。
func occupied(carID string, period valueobject.TimeRange, reservations []entity.Reservation, except string) bool {
	for _, r := range reservations {
		if r.ID != except && r.CarID == carID && r.Status.OccupiesCar() && r.Period.Overlaps(period) {
			return true
		}
	}
	return false
}
