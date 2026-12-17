// Package testutil は、usecase のテストで使う fake と、共通の準備(環境)を提供する。
// テスト以外から import しないこと。
package testutil

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/enoro/eiger-webapp/miniapps/car/backend/internal/domain/entity"
	"github.com/enoro/eiger-webapp/miniapps/car/backend/internal/domain/valueobject"
	"github.com/enoro/eiger-webapp/miniapps/car/backend/internal/repository/memory"
	"github.com/enoro/eiger-webapp/miniapps/car/backend/internal/usecase/port"
)

const (
	CircleID = "circle-1"
	CarID    = "car-1"
	Member1  = "member-1"
	Member2  = "member-2"
	// Outsider は、どのサークルのメンバーでもない人。
	Outsider = "outsider"
)

// FakeDirectory は、本体が実装する「サークルのメンバー判定」の fake。
type FakeDirectory struct {
	members map[string]map[string]bool
}

func NewDirectory() *FakeDirectory {
	return &FakeDirectory{members: map[string]map[string]bool{}}
}

func (d *FakeDirectory) Add(circleID, memberID string) {
	if d.members[circleID] == nil {
		d.members[circleID] = map[string]bool{}
	}
	d.members[circleID][memberID] = true
}

func (d *FakeDirectory) IsMember(_ context.Context, circleID, memberID string) (bool, error) {
	return d.members[circleID][memberID], nil
}

// FakeNotifier は、送られたキャンセル待ちの通知を記録する。
type FakeNotifier struct {
	Sent  []port.WaitlistNotice // 予約者への「キャンセル待ちがいる」通知
	Freed []port.FreedNotice    // キャンセル待ちの人への「空きが出た」通知
}

func (n *FakeNotifier) NotifyWaitlisted(_ context.Context, notice port.WaitlistNotice) {
	n.Sent = append(n.Sent, notice)
}

func (n *FakeNotifier) NotifyFreed(_ context.Context, notice port.FreedNotice) {
	n.Freed = append(n.Freed, notice)
}

// FixedClock は、常に同じ時刻を返す時計。
type FixedClock struct{ T time.Time }

func (c FixedClock) Now() time.Time { return c.T }

// SeqID は、"id-1", "id-2", ... と採番する。
type SeqID struct{ n int }

func (s *SeqID) NewID() string {
	s.n++
	return fmt.Sprintf("id-%d", s.n)
}

// Env は、usecase のテストの共通の準備。
//   - サークル circle-1 に、メンバー member-1 と member-2 がいる(outsider はいない)
//   - circle-1 に、利用できる車 car-1 が 1 台ある
//   - 現在時刻は 2026-12-01 09:00 UTC で固定
type Env struct {
	Cars         *memory.CarRepository
	Reservations *memory.ReservationRepository
	Locations    *memory.LocationReportRepository
	Returns      *memory.ReturnRecorder
	Waitlist     *memory.WaitlistRepository
	Notifier     *FakeNotifier
	Members      *FakeDirectory
	Names        FakeNames
	Grades       FakeGrades
	Messenger    *FakeMessenger
	Clock        FixedClock
	IDs          *SeqID
	Car          entity.Car
}

func NewEnv(t *testing.T) *Env {
	t.Helper()
	reservations := memory.NewReservationRepository()
	locations := memory.NewLocationReportRepository()
	e := &Env{
		Cars:         memory.NewCarRepository(),
		Reservations: reservations,
		Locations:    locations,
		Returns:      memory.NewReturnRecorder(reservations, locations),
		Waitlist:     memory.NewWaitlistRepository(),
		Notifier:     &FakeNotifier{},
		Members:      NewDirectory(),
		Names:        FakeNames{Member1: "たろう", Member2: "はなこ"},
		Grades:       FakeGrades{Member2: "B2"},
		Messenger:    &FakeMessenger{},
		Clock:        FixedClock{T: time.Date(2026, 12, 1, 9, 0, 0, 0, time.UTC)},
		IDs:          &SeqID{},
		Car:          entity.Car{ID: CarID, CircleID: CircleID, Name: "サークルカー", PlateNumber: "品川 300 あ 12-34", Available: true},
	}
	e.Members.Add(CircleID, Member1)
	e.Members.Add(CircleID, Member2)
	if err := e.Cars.Save(context.Background(), e.Car); err != nil {
		t.Fatal(err)
	}
	return e
}

// After は、現在時刻から hours 時間後の時刻を返す。
func (e *Env) After(hours int) time.Time { return e.Clock.T.Add(time.Duration(hours) * time.Hour) }

func (e *Env) Period(t *testing.T, startH, endH int) valueobject.TimeRange {
	t.Helper()
	p, err := valueobject.NewTimeRange(e.After(startH), e.After(endH))
	if err != nil {
		t.Fatal(err)
	}
	return p
}

// SeedReservation は、memberID が car-1 を startH〜endH 時間後で予約した状態(reserved)を保存して返す。
func (e *Env) SeedReservation(t *testing.T, memberID string, startH, endH int) entity.Reservation {
	t.Helper()
	r, err := entity.NewReservation(e.IDs.NewID(), e.Car, memberID, e.Period(t, startH, endH), nil, e.Clock.T)
	if err != nil {
		t.Fatal(err)
	}
	if err := e.Reservations.Save(context.Background(), r); err != nil {
		t.Fatal(err)
	}
	return r
}

// SeedWaitlist は、memberID が car-1 の startH〜endH 時間後にキャンセル待ちしている状態(waiting)を保存して返す。
// 申請のルール(先に予約があること)は経由せず、状態だけを作る。
func (e *Env) SeedWaitlist(t *testing.T, memberID string, startH, endH int) entity.WaitlistEntry {
	t.Helper()
	w := entity.WaitlistEntry{
		ID: e.IDs.NewID(), CarID: e.Car.ID, CircleID: e.Car.CircleID, MemberID: memberID,
		Period: e.Period(t, startH, endH), Status: entity.WaitlistWaiting, CreatedAt: e.Clock.T,
	}
	if err := e.Waitlist.Save(context.Background(), w); err != nil {
		t.Fatal(err)
	}
	return w
}

// SeedInUse は、SeedReservation した予約を、利用中(in_use)にして保存して返す。
func (e *Env) SeedInUse(t *testing.T, memberID string, startH, endH int) entity.Reservation {
	t.Helper()
	r := e.SeedReservation(t, memberID, startH, endH)
	if err := r.Start(memberID); err != nil {
		t.Fatal(err)
	}
	if err := e.Reservations.Save(context.Background(), r); err != nil {
		t.Fatal(err)
	}
	return r
}

// FakeNames は、本体が実装する「メンバーの表示名」の fake。
type FakeNames map[string]string

func (n FakeNames) DisplayNames(_ context.Context, ids []string) (map[string]string, error) {
	out := map[string]string{}
	for _, id := range ids {
		if name, ok := n[id]; ok {
			out[id] = name
		}
	}
	return out, nil
}

// FakeGrades は、本体が実装する「メンバーの学年」の fake。
type FakeGrades map[string]string

func (g FakeGrades) Grades(_ context.Context, ids []string) (map[string]string, error) {
	out := map[string]string{}
	for _, id := range ids {
		if grade, ok := g[id]; ok {
			out[id] = grade
		}
	}
	return out, nil
}

// SentMessage は、FakeMessenger が記録した、1 件の送信。
type SentMessage struct{ To, Text string }

// FakeMessenger は、メッセージを送らずに記録する fake。
type FakeMessenger struct{ Sent []SentMessage }

func (m *FakeMessenger) Send(_ context.Context, memberID, text string) {
	m.Sent = append(m.Sent, SentMessage{To: memberID, Text: text})
}

// To は、memberID 宛に記録された送信を返す。
func (m *FakeMessenger) To(memberID string) []SentMessage {
	var out []SentMessage
	for _, s := range m.Sent {
		if s.To == memberID {
			out = append(out, s)
		}
	}
	return out
}
