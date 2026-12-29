// Package miniapp は、ミニアプリ(miniapps/<name>/backend)を本体に組み込む唯一の場所。
// ミニアプリを足すときは、Mounts に1件足すだけでよい。
package miniapp

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/rs/zerolog"

	car "github.com/enoro/eiger-webapp/miniapps/car/backend"
	event "github.com/enoro/eiger-webapp/miniapps/event/backend"

	"github.com/enoro/eiger-webapp/backend/internal/domain/entity"
	domainrepo "github.com/enoro/eiger-webapp/backend/internal/domain/repository"
	httphandler "github.com/enoro/eiger-webapp/backend/internal/handler/http"
	"github.com/enoro/eiger-webapp/backend/internal/handler/http/middleware"
	"github.com/enoro/eiger-webapp/backend/pkg/apperrors"
	"github.com/enoro/eiger-webapp/backend/pkg/linemsg"
)

// Mounts は、ミニアプリのマイグレーションを適用し、本体のルーターに載せる組を返す。
// db が nil の場合、ミニアプリは memory(再起動で消える)で動く。
//
// 載せ先のルーターは、ミニアプリを JWTAuth の内側に置く(NewRouter)。
// ミニアプリは、そこで本体が検証した本人の情報を、host 経由で受け取る。
func Mounts(ctx context.Context, db *pgxpool.Pool, members domainrepo.CircleMemberRepository, profiles domainrepo.UserProfileRepository, opts ...Option) ([]httphandler.Mount, error) {
	var o options
	for _, opt := range opts {
		opt(&o)
	}
	if db != nil {
		if err := car.Migrate(ctx, db); err != nil {
			return nil, fmt.Errorf("migrate car: %w", err)
		}
		if err := event.Migrate(ctx, db); err != nil {
			return nil, fmt.Errorf("migrate event: %w", err)
		}
	}
	h := host{members: members, profiles: profiles}
	var eventGroups event.LineGroups
	if o.groups != nil {
		eventGroups = lineGroups{repo: o.groups}
	}
	var (
		messenger      car.Messenger
		eventMessenger event.Messenger
	)
	if o.line != nil {
		m := lineMessenger{users: o.line.users, pusher: o.line.pusher, log: o.line.log}
		messenger, eventMessenger = m, m
	}
	return []httphandler.Mount{
		{Name: "car", Handler: car.NewHandler(car.Deps{Members: h, Identity: h, Names: h, Grades: h, Messenger: messenger, DB: db})},
		{Name: "event", Handler: event.NewHandler(event.Deps{Members: h, Identity: h, Names: h, Messenger: eventMessenger, LineGroups: eventGroups, DB: db})},
	}, nil
}

type options struct {
	line             *lineNotify
	groups           domainrepo.CircleLineGroupRepository
	eventPageBaseURL string
}

type lineNotify struct {
	users  domainrepo.UserRepository
	pusher Pusher
	log    zerolog.Logger
}

// Option は、Mounts の任意の設定。
type Option func(*options)

// WithLineNotifier は、ミニアプリからの通知(車の予約の前後通知など)を、LINE の push で送るようにする。指定しなければ通知は送らない。
func WithLineNotifier(users domainrepo.UserRepository, pusher Pusher, log zerolog.Logger) Option {
	return func(o *options) {
		o.line = &lineNotify{users: users, pusher: pusher, log: log}
	}
}

// host は、ミニアプリが求める interface(Identity / MemberDirectory / MemberNames / MemberGrades)を、本体の認証とサークル管理で実装する。
type host struct {
	members  domainrepo.CircleMemberRepository
	profiles domainrepo.UserProfileRepository
}

// MemberID は、本体の JWTAuth が context に入れた claims から、本人の user_id を取り出す。
func (host) MemberID(r *http.Request) (string, bool) {
	claims, ok := middleware.ClaimsFromContext(r.Context())
	if !ok || claims.UserID == "" {
		return "", false
	}
	return claims.UserID, true
}

// IsMember は、そのサークルの承認済みメンバー(admin / member)かを返す。
// 参加申請中(visitor)は、メンバーとみなさない。
func (h host) IsMember(ctx context.Context, circleID, memberID string) (bool, error) {
	m, err := h.members.FindByCircleAndUser(ctx, circleID, memberID)
	if errors.Is(err, apperrors.ErrNotFound) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return m.Role == entity.CircleRoleAdmin || m.Role == entity.CircleRoleMember, nil
}

// IsAdmin は、そのサークルの管理者(admin)かを返す。
func (h host) IsAdmin(ctx context.Context, circleID, memberID string) (bool, error) {
	m, err := h.members.FindByCircleAndUser(ctx, circleID, memberID)
	if errors.Is(err, apperrors.ErrNotFound) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return m.Role == entity.CircleRoleAdmin, nil
}

// DisplayNames は、ユーザーのプロフィールの表示名を、ユーザー ID ごとに返す。
// プロフィールが無い人は、結果に含めない。
func (h host) DisplayNames(ctx context.Context, memberIDs []string) (map[string]string, error) {
	out := make(map[string]string, len(memberIDs))
	for _, id := range memberIDs {
		if _, done := out[id]; done {
			continue
		}
		p, err := h.profiles.FindByUserID(ctx, id)
		if errors.Is(err, apperrors.ErrNotFound) {
			continue
		}
		if err != nil {
			return nil, err
		}
		out[id] = p.DisplayName
	}
	return out, nil
}

// Grades は、ユーザーのプロフィールの学年を、ユーザー ID ごとに返す。
// プロフィールが無い人、学年が未設定の人は、結果に含めない。
func (h host) Grades(ctx context.Context, memberIDs []string) (map[string]string, error) {
	out := make(map[string]string, len(memberIDs))
	for _, id := range memberIDs {
		if _, done := out[id]; done {
			continue
		}
		p, err := h.profiles.FindByUserID(ctx, id)
		if errors.Is(err, apperrors.ErrNotFound) {
			continue
		}
		if err != nil {
			return nil, err
		}
		if p.Grade != "" {
			out[id] = string(p.Grade)
		}
	}
	return out, nil
}

// WithLineGroups は、サークルの LINE グループの連携状況を、ミニアプリ(イベントの告知の予約)に渡す。指定しなければ、どのサークルも未連携として扱う。
func WithLineGroups(repo domainrepo.CircleLineGroupRepository) Option {
	return func(o *options) { o.groups = repo }
}

// lineGroups は、event.LineGroups を、本体の「サークルと LINE グループの対応」で実装する。
type lineGroups struct {
	repo domainrepo.CircleLineGroupRepository
}

// IsLinked は、そのサークルに LINE グループが紐づいているかを返す。
func (g lineGroups) IsLinked(ctx context.Context, circleID string) (bool, error) {
	_, err := g.repo.FindGroupID(ctx, circleID)
	if errors.Is(err, apperrors.ErrNotFound) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return true, nil
}

// WithEventPageBaseURL は、イベントページの URL の元(例: https://app.example.com)を渡す。告知の文面のリンクに使う。
func WithEventPageBaseURL(url string) Option {
	return func(o *options) { o.eventPageBaseURL = url }
}

// Worker は、サーバーと同じ寿命で動かす、ミニアプリの定期実行。
type Worker struct {
	Name string
	// Run は、ctx が終わるまで戻らない。別のゴルーチンで動かすこと。
	Run func(ctx context.Context)
}

// Workers は、ミニアプリの定期実行(イベントの告知の送信)を返す。db が無い、LINE の送信手段が無い、
// サークルの LINE グループの対応が無い、イベントページの URL の元が無い、のどれかのときは、何も返さない。
func Workers(db *pgxpool.Pool, opts ...Option) []Worker {
	var o options
	for _, opt := range opts {
		opt(&o)
	}
	if db == nil || o.line == nil || o.groups == nil {
		return nil
	}
	s := event.NewScheduler(event.Deps{
		DB:               db,
		GroupSender:      groupSender{groups: o.groups, pusher: o.line.pusher},
		EventPageBaseURL: o.eventPageBaseURL,
	})
	if s == nil {
		return nil
	}
	return []Worker{{Name: "event-announcements", Run: s.Run}}
}

// groupSender は、event.GroupSender を、サークルと LINE グループの対応と LINE の push で実装する。
type groupSender struct {
	groups           domainrepo.CircleLineGroupRepository
	eventPageBaseURL string
	pusher           Pusher
}

var _ event.GroupSender = groupSender{}

// SendToGroup は、サークルが連携した LINE グループへ、文面をそのまま送る。連携が無い・送れないときはエラーを返す。
func (g groupSender) SendToGroup(ctx context.Context, circleID, text string) error {
	groupID, err := g.groups.FindGroupID(ctx, circleID)
	if err != nil {
		return fmt.Errorf("サークルの LINE グループを取得できない: %w", err)
	}
	return g.pusher.Push(ctx, groupID, linemsg.Text(text))
}
