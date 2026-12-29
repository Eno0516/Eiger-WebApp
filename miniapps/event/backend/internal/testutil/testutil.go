// Package testutil は、usecase のテストで使う fake と、共通の準備(環境)を提供する。
// テスト以外から import しないこと。
package testutil

import (
	"context"
	"errors"
	"fmt"
	"sync"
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

// FakeApplications は、「イベントに参加申込が入っているか」の fake。
type FakeApplications struct{ applied map[string]bool }

func NewApplications() *FakeApplications { return &FakeApplications{applied: map[string]bool{}} }

// Add は、イベントに参加申込が入った状態にする。
func (a *FakeApplications) Add(eventID string) { a.applied[eventID] = true }

func (a *FakeApplications) HasApplications(_ context.Context, eventID string) (bool, error) {
	return a.applied[eventID], nil
}

// FakeNicknames は、メンバーのあだ名の fake。
type FakeNicknames map[string]string

func (n FakeNicknames) DisplayNames(_ context.Context, memberIDs []string) (map[string]string, error) {
	out := map[string]string{}
	for _, id := range memberIDs {
		if name, ok := n[id]; ok {
			out[id] = name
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

// Env は、usecase のテストの共通の準備。
//   - サークル circle-1 に、管理者 admin-1 と、一般メンバー member-1 がいる(outsider はいない)
//   - 現在時刻は 2026-12-01 09:00 UTC で固定
type Env struct {
	Events           *memory.EventRepository
	DefaultQuestions *memory.DefaultQuestionRepository
	EventQuestions   *memory.EventQuestionRepository
	Members          *FakeDirectory
	Applications     *FakeApplications
	Participations   *memory.ParticipationRepository
	Nicknames        FakeNicknames
	Announcements    *memory.AnnouncementRepository
	LineGroups       FakeLineGroups
	Messenger        *FakeMessenger
	Clock            FixedClock
	IDs              *SeqID
}

func NewEnv() *Env {
	members := NewDirectory()
	members.AddAdmin(CircleID, Admin)
	members.AddMember(CircleID, Member1)
	return &Env{
		Events:           memory.NewEventRepository(),
		DefaultQuestions: memory.NewDefaultQuestionRepository(),
		EventQuestions:   memory.NewEventQuestionRepository(),
		Members:          members,
		Applications:     NewApplications(),
		Participations:   memory.NewParticipationRepository(),
		Nicknames:        FakeNicknames{Admin: "かんり", Member1: "めんばー"},
		Announcements:    memory.NewAnnouncementRepository(),
		LineGroups:       FakeLineGroups{CircleID: true},
		Messenger:        &FakeMessenger{},
		Clock:            FixedClock{T: time.Date(2026, 12, 1, 9, 0, 0, 0, time.UTC)},
		IDs:              &SeqID{},
	}
}

// FakeLineGroups は、LINE グループを連携済みのサークルの fake。
type FakeLineGroups map[string]bool

func (g FakeLineGroups) IsLinked(_ context.Context, circleID string) (bool, error) {
	return g[circleID], nil
}

// GroupMessage は、FakeGroupSender が記録した、サークルのグループへの 1 件の送信。
type GroupMessage struct{ CircleID, Text string }

// FakeGroupSender は、サークルの LINE グループへ送らずに記録する fake。複数の実行から同時に呼ばれても安全。
// Err が nil でなければ送信に失敗する。FailFirst が 1 以上なら、最初のその回数だけ失敗する。
type FakeGroupSender struct {
	mu        sync.Mutex
	Sent      []GroupMessage
	Calls     int
	Err       error
	FailFirst int
}

func (s *FakeGroupSender) SendToGroup(_ context.Context, circleID, text string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.Calls++
	if s.Err != nil {
		return s.Err
	}
	if s.Calls <= s.FailFirst {
		return errors.New("fake: send failed")
	}
	s.Sent = append(s.Sent, GroupMessage{CircleID: circleID, Text: text})
	return nil
}
