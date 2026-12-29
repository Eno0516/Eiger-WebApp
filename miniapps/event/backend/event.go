// Package event は、「イベント」ミニアプリの、本体から見える唯一の入口。
// 本体は NewHandler で受け取った http.Handler を、好きなパスに Mount するだけでよい
// (例: chi なら r.Mount("/api/v1/miniapps/event", event.NewHandler(deps)))。
// ミニアプリの内部(internal/)には、本体からは触れない。
package event

import (
	"context"
	"net/http"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/enoro/eiger-webapp/miniapps/event/backend/internal/domain/repository"
	httphandler "github.com/enoro/eiger-webapp/miniapps/event/backend/internal/handler/http"
	"github.com/enoro/eiger-webapp/miniapps/event/backend/internal/infrastructure/migrate"
	"github.com/enoro/eiger-webapp/miniapps/event/backend/internal/infrastructure/system"
	"github.com/enoro/eiger-webapp/miniapps/event/backend/internal/repository/memory"
	"github.com/enoro/eiger-webapp/miniapps/event/backend/internal/repository/postgres"
	eventusecase "github.com/enoro/eiger-webapp/miniapps/event/backend/internal/usecase/event"
	"github.com/enoro/eiger-webapp/miniapps/event/backend/internal/usecase/port"
	"github.com/enoro/eiger-webapp/miniapps/event/backend/migrations"
)

// MemberDirectory は、サークルでの立場の判定。本体(サークル管理)が実装して渡す。
type MemberDirectory interface {
	// IsMember は、そのサークルの承認済みメンバー(管理者を含む)か。
	IsMember(ctx context.Context, circleID, memberID string) (bool, error)
	// IsAdmin は、そのサークルの管理者か。
	IsAdmin(ctx context.Context, circleID, memberID string) (bool, error)
}

// Identity は、リクエストから「誰が操作しているか」を取り出す。本体の認証(JWT)が実装して渡す。
// 取り出せなければ ok=false(未認証)を返す。
type Identity interface {
	MemberID(r *http.Request) (memberID string, ok bool)
}

// MemberNames は、メンバーの、アプリ内のあだ名(本名ではない)を引く。本体(プロフィール)が実装して渡す。
// あだ名が分からないメンバーは、結果に含めなくてよい。
type MemberNames interface {
	DisplayNames(ctx context.Context, memberIDs []string) (map[string]string, error)
}

// LineGroups は、サークルの LINE グループが連携済みかを答える。連携は本体が持つ。
type LineGroups = port.LineGroups

// noLineGroups は、LINE グループを引く手段が渡されなかったときの代わり。
type noLineGroups struct{}

func (noLineGroups) IsLinked(context.Context, string) (bool, error) { return false, nil }

// Messenger は、メンバー本人にメッセージを送る。参加可になった人に、LINE グループの URL を届けるのに使う。
// 文面はミニアプリが作り、宛先(LINE など)の解決と送信は本体が持つ。通知は付随で、失敗しても決定は成功のまま。
type Messenger = port.Messenger

// Deps は、本体がミニアプリに渡すもの。
type Deps struct {
	Members  MemberDirectory
	Identity Identity
	Names    MemberNames
	// LineGroups は、サークルの LINE グループが連携済みかを答える。nil の場合は、どのサークルも未連携として扱う(告知の予約はできない)。
	LineGroups LineGroups
	// Messenger が nil の場合、参加可になっても通知は送らない。
	Messenger Messenger
	// DB が nil の場合は、memory(再起動で消える)で動く。開発・デモ用。
	// 本番は、先に Migrate を実行した DB を渡すこと。
	DB *pgxpool.Pool
}

// Migrate は、ミニアプリの DB マイグレーションを適用する。本体の起動時に、NewHandler の前に呼ぶ。
// 版管理の表は event_schema_migrations で、本体のマイグレーションとは独立している。何度呼んでも安全。
func Migrate(ctx context.Context, db *pgxpool.Pool) error {
	return migrate.Run(ctx, db, migrations.FS)
}

// noNames は、あだ名を引く手段が渡されなかったときの代わり。誰のあだ名も返さない。
type noNames struct{}

func (noNames) DisplayNames(context.Context, []string) (map[string]string, error) { return nil, nil }

// NewHandler は、イベント API の http.Handler を返す。
func NewHandler(deps Deps) http.Handler {
	var (
		events         repository.EventRepository
		defaults       repository.DefaultQuestionRepository
		questions      repository.EventQuestionRepository
		participations repository.ParticipationRepository
		announcements  repository.AnnouncementRepository
	)
	if deps.DB != nil {
		events = postgres.NewEventRepository(deps.DB)
		defaults = postgres.NewDefaultQuestionRepository(deps.DB)
		questions = postgres.NewEventQuestionRepository(deps.DB)
		participations = postgres.NewParticipationRepository(deps.DB)
		announcements = postgres.NewAnnouncementRepository(deps.DB)
	} else {
		events = memory.NewEventRepository()
		defaults = memory.NewDefaultQuestionRepository()
		questions = memory.NewEventQuestionRepository()
		participations = memory.NewParticipationRepository()
		announcements = memory.NewAnnouncementRepository()
	}
	var names MemberNames = noNames{}
	if deps.Names != nil {
		names = deps.Names
	}
	var groups LineGroups = noLineGroups{}
	if deps.LineGroups != nil {
		groups = deps.LineGroups
	}
	clock := system.Clock{}
	ids := system.RandomID{}

	return httphandler.New(httphandler.UseCases{
		Create:                 eventusecase.NewCreate(events, defaults, questions, deps.Members, clock, ids),
		List:                   eventusecase.NewList(events, deps.Members),
		Get:                    eventusecase.NewGet(events, questions, participations, deps.Members, names),
		SetDefaultQuestions:    eventusecase.NewSetDefaultQuestions(defaults, deps.Members),
		ListDefaultQuestions:   eventusecase.NewListDefaultQuestions(defaults, deps.Members),
		SetQuestions:           eventusecase.NewSetQuestions(events, questions, participations, deps.Members, ids),
		ListQuestions:          eventusecase.NewListQuestions(events, questions, deps.Members),
		Apply:                  eventusecase.NewApply(events, questions, participations, deps.Members, clock),
		UpdateAnswers:          eventusecase.NewUpdateAnswers(events, questions, participations, deps.Members, clock),
		Confirm:                eventusecase.NewConfirm(events, deps.Members, clock),
		ListParticipants:       eventusecase.NewListParticipants(events, participations, deps.Members, names),
		DecideParticipants:     eventusecase.NewDecideParticipants(events, participations, deps.Members, clock, deps.Messenger),
		ScheduleAnnouncement:   eventusecase.NewScheduleAnnouncement(events, announcements, groups, deps.Members, clock, ids),
		RescheduleAnnouncement: eventusecase.NewRescheduleAnnouncement(events, announcements, deps.Members, clock),
		CancelAnnouncement:     eventusecase.NewCancelAnnouncement(events, announcements, deps.Members, clock),
		ListAnnouncements:      eventusecase.NewListAnnouncements(events, announcements, groups, deps.Members),
	}, deps.Identity)
}
