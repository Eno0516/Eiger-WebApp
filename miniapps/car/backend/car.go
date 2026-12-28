// Package car は、「車の予約」ミニアプリの、本体から見える唯一の入口。
// 本体は NewHandler で受け取った http.Handler を、好きなパスに Mount するだけでよい
// (例: chi なら r.Mount("/api/v1/miniapps/car", car.NewHandler(deps)))。
// ミニアプリの内部(internal/)には、本体からは触れない。
package car

import (
	"context"
	"net/http"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/enoro/eiger-webapp/miniapps/car/backend/internal/domain/repository"
	httphandler "github.com/enoro/eiger-webapp/miniapps/car/backend/internal/handler/http"
	"github.com/enoro/eiger-webapp/miniapps/car/backend/internal/infrastructure/migrate"
	"github.com/enoro/eiger-webapp/miniapps/car/backend/internal/infrastructure/system"
	"github.com/enoro/eiger-webapp/miniapps/car/backend/internal/repository/memory"
	"github.com/enoro/eiger-webapp/miniapps/car/backend/internal/repository/postgres"
	carusecase "github.com/enoro/eiger-webapp/miniapps/car/backend/internal/usecase/car"
	"github.com/enoro/eiger-webapp/miniapps/car/backend/internal/usecase/location"
	"github.com/enoro/eiger-webapp/miniapps/car/backend/internal/usecase/membership"
	"github.com/enoro/eiger-webapp/miniapps/car/backend/internal/usecase/port"
	"github.com/enoro/eiger-webapp/miniapps/car/backend/internal/usecase/reservation"
	"github.com/enoro/eiger-webapp/miniapps/car/backend/migrations"
)

// MemberDirectory は、「そのサークルのメンバーか」の判定。本体(サークル管理)が実装して渡す。
type MemberDirectory interface {
	IsMember(ctx context.Context, circleID, memberID string) (bool, error)
}

// MemberNames は、メンバーの表示名を引く。本体(プロフィール)が実装して渡す。
// 名前が分からないメンバーは、結果に含めなくてよい。
type MemberNames interface {
	DisplayNames(ctx context.Context, memberIDs []string) (map[string]string, error)
}

// Identity は、リクエストから「誰が操作しているか」を取り出す。本体の認証(JWT)が実装して渡す。
// 取り出せなければ ok=false(未認証)を返す。
type Identity interface {
	MemberID(r *http.Request) (memberID string, ok bool)
}

// MemberGrades は、メンバーの学年を引く。本体(プロフィール)が実装して渡す。
// 学年が分からないメンバーは、結果に含めなくてよい。
type MemberGrades interface {
	Grades(ctx context.Context, memberIDs []string) (map[string]string, error)
}

// Messenger は、メンバー本人にメッセージを送る。同じ車の前後 3 時間以内に別の予約があるときの双方への通知と、
// キャンセル待ちの通知(予約者への「キャンセル待ちがいる」・キャンセル待ちの人への「空きが出た」)に使う。
// 文面はミニアプリが作り、宛先(LINE など)の解決と送信は本体が持つ。
type Messenger = port.Messenger

// Deps は、本体がミニアプリに渡すもの。
type Deps struct {
	Members  MemberDirectory
	Identity Identity
	// Names が nil の場合、カレンダーに予約した人の名前は出ない。
	Names MemberNames
	// Grades が nil の場合、通知の文面に学年は出ない。
	Grades MemberGrades
	// Messenger が nil の場合、前後の予約やキャンセル待ちの通知は送らない。
	Messenger Messenger
	// DB が nil の場合は、memory(再起動で消える)で動く。開発・デモ用。
	// 本番は、先に Migrate を実行した DB を渡すこと。
	DB *pgxpool.Pool
}

// Migrate は、ミニアプリの DB マイグレーションを適用する。本体の起動時に、NewHandler の前に呼ぶ。
// 版管理の表は car_schema_migrations で、本体のマイグレーションとは独立している。何度呼んでも安全。
func Migrate(ctx context.Context, db *pgxpool.Pool) error {
	return migrate.Run(ctx, db, migrations.FS)
}

// NewHandler は、車の予約 API の http.Handler を返す。
func NewHandler(deps Deps) http.Handler {
	var (
		cars         repository.CarRepository
		reservations repository.ReservationRepository
		locations    repository.LocationReportRepository
		returns      repository.ReturnRecorder
		waitlist     repository.WaitlistRepository
	)
	if deps.DB != nil {
		cars = postgres.NewCarRepository(deps.DB)
		reservations = postgres.NewReservationRepository(deps.DB)
		locations = postgres.NewLocationReportRepository(deps.DB)
		returns = postgres.NewReturnRecorder(deps.DB)
		waitlist = postgres.NewWaitlistRepository(deps.DB)
	} else {
		memReservations := memory.NewReservationRepository()
		memLocations := memory.NewLocationReportRepository()
		cars = memory.NewCarRepository()
		reservations = memReservations
		locations = memLocations
		returns = memory.NewReturnRecorder(memReservations, memLocations)
		waitlist = memory.NewWaitlistRepository()
	}
	var names membership.NameResolver = noNames{}
	if deps.Names != nil {
		names = deps.Names
	}
	var grades membership.GradeResolver = noGrades{}
	if deps.Grades != nil {
		grades = deps.Grades
	}
	var messenger port.Messenger = port.NopMessenger{}
	if deps.Messenger != nil {
		messenger = deps.Messenger
	}
	adjacent := reservation.NewAdjacentNotifier(reservations, names, grades, messenger)
	waitlistNotifier := reservation.NewWaitlistMessenger(messenger)
	clock := system.Clock{}
	ids := system.RandomID{}

	return httphandler.New(httphandler.UseCases{
		ListCars:              carusecase.NewList(cars, deps.Members),
		CreateReservation:     reservation.NewCreate(cars, reservations, deps.Members, clock, ids, adjacent),
		CancelReservation:     reservation.NewCancel(cars, reservations, waitlist, deps.Members, waitlistNotifier),
		JoinWaitlist:          reservation.NewWaitlist(cars, reservations, waitlist, deps.Members, waitlistNotifier, clock, ids),
		WithdrawWaitlist:      reservation.NewWithdrawWaitlist(waitlist, deps.Members),
		ListMyWaitlist:        reservation.NewListMyWaitlist(waitlist, deps.Members, clock),
		RescheduleReservation: reservation.NewReschedule(cars, reservations, waitlist, deps.Members, clock, adjacent, waitlistNotifier),
		StartReservation:      reservation.NewStart(reservations, deps.Members),
		ReturnReservation:     reservation.NewReturn(reservations, returns, deps.Members, clock),
		ListByRange:           reservation.NewListByRange(reservations, deps.Members, names),
		ListMine:              reservation.NewListMine(reservations, deps.Members),
		ReportLocation:        location.NewReport(reservations, locations, deps.Members, clock),
		GetLocation:           location.NewGet(cars, locations, deps.Members),
	}, deps.Identity)
}

// noNames は、表示名を引く手段が渡されなかったときの代わり。誰の名前も返さない。
type noNames struct{}

func (noNames) DisplayNames(context.Context, []string) (map[string]string, error) { return nil, nil }

// noGrades は、学年を引く手段が渡されなかったときの代わり。誰の学年も返さない。
type noGrades struct{}

func (noGrades) Grades(context.Context, []string) (map[string]string, error) { return nil, nil }
