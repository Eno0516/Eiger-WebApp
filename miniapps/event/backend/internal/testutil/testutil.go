// Package testutil は、usecase のテストで使う fake と、共通の準備(環境)を提供する。
// テスト以外から import しないこと。
package testutil

import (
	"context"
	"fmt"
	"time"

	"github.com/enoro/eiger-webapp/miniapps/event/backend/internal/repository/memory"
)

const (
	CircleID = "circle-1"
	Admin    = "admin-1"
	Member1  = "member-1"
	// Outsider は、どのサークルのメンバーでもない人。
	Outsider = "outsider"
)

// FakeDirectory は、本体が実装する「サークルでの立場の判定」の fake。管理者は、メンバーでもある。
type FakeDirectory struct {
	members map[string]map[string]bool
	admins  map[string]map[string]bool
}

func NewDirectory() *FakeDirectory {
	return &FakeDirectory{members: map[string]map[string]bool{}, admins: map[string]map[string]bool{}}
}

func add(m map[string]map[string]bool, circleID, memberID string) {
	if m[circleID] == nil {
		m[circleID] = map[string]bool{}
	}
	m[circleID][memberID] = true
}

func (d *FakeDirectory) AddMember(circleID, memberID string) { add(d.members, circleID, memberID) }

func (d *FakeDirectory) AddAdmin(circleID, memberID string) {
	add(d.members, circleID, memberID)
	add(d.admins, circleID, memberID)
}

func (d *FakeDirectory) IsMember(_ context.Context, circleID, memberID string) (bool, error) {
	return d.members[circleID][memberID], nil
}

func (d *FakeDirectory) IsAdmin(_ context.Context, circleID, memberID string) (bool, error) {
	return d.admins[circleID][memberID], nil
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
//   - サークル circle-1 に、管理者 admin-1 と、一般メンバー member-1 がいる(outsider はいない)
//   - 現在時刻は 2026-12-01 09:00 UTC で固定
type Env struct {
	Events  *memory.EventRepository
	Members *FakeDirectory
	Clock   FixedClock
	IDs     *SeqID
}

func NewEnv() *Env {
	members := NewDirectory()
	members.AddAdmin(CircleID, Admin)
	members.AddMember(CircleID, Member1)
	return &Env{
		Events:  memory.NewEventRepository(),
		Members: members,
		Clock:   FixedClock{T: time.Date(2026, 12, 1, 9, 0, 0, 0, time.UTC)},
		IDs:     &SeqID{},
	}
}
