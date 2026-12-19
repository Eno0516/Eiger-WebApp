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

// NewWaitlistEntry は、検証済みの値から、キャンセル待ち中の申請を作る。
// 申請してよいかの判定(車の利用可否・過去日・自分の予約・二重申請など)は、domain/service の WaitlistPolicy が行う。
func NewWaitlistEntry(id string, car Car, memberID string, period valueobject.TimeRange, now time.Time) WaitlistEntry {
	return WaitlistEntry{
		ID:        id,
		CarID:     car.ID,
		CircleID:  car.CircleID,
		MemberID:  memberID,
		Period:    period,
		Status:    WaitlistWaiting,
		CreatedAt: now,
	}
}
