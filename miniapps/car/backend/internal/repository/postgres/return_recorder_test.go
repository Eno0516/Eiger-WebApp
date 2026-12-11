package postgres_test

import (
	"context"
	"testing"
	"time"

	"github.com/enoro/eiger-webapp/miniapps/car/backend/internal/domain/entity"
	"github.com/enoro/eiger-webapp/miniapps/car/backend/internal/domain/valueobject"
	"github.com/enoro/eiger-webapp/miniapps/car/backend/internal/repository/postgres"
	"github.com/enoro/eiger-webapp/miniapps/car/backend/internal/repository/repotest"
	"github.com/enoro/eiger-webapp/miniapps/car/backend/internal/testutil/pgtest"
)

func TestReturnRecorder_契約(t *testing.T) {
	repotest.RunReturnRecorderContract(t, func(t *testing.T) repotest.ReturnRepos {
		pool := pgtest.New(t)
		return repotest.ReturnRepos{
			Recorder:     postgres.NewReturnRecorder(pool),
			Reservations: postgres.NewReservationRepository(pool),
			Locations:    postgres.NewLocationReportRepository(pool),
		}
	})
}

// 返却と駐車場所の保存は、1 つのトランザクション。片方が失敗したら、もう片方も取り消される。
func TestReturnRecorder_駐車場所の保存に失敗したら返却も取り消される(t *testing.T) {
	ctx := context.Background()
	pool := pgtest.New(t)
	reservations := postgres.NewReservationRepository(pool)
	locations := postgres.NewLocationReportRepository(pool)
	recorder := postgres.NewReturnRecorder(pool)

	start := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	period, err := valueobject.NewTimeRange(start, start.Add(2*time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	inUse := entity.Reservation{ID: "r1", CarID: "car-1", CircleID: "circle-1", MemberID: "m1", Period: period, Status: entity.StatusInUse}
	if err := reservations.Save(ctx, inUse); err != nil {
		t.Fatal(err)
	}

	returned := inUse
	returned.Status = entity.StatusReturned
	returned.DistanceKm = 42
	// リンクが空の申告は、DB の制約(car_location_reports_link_present)で保存に失敗する。
	broken := entity.LocationReport{CarID: "car-1", CircleID: "circle-1", ReservationID: "r1", MemberID: "m1", ReportedAt: start}

	if err := recorder.RecordReturn(ctx, returned, &broken); err == nil {
		t.Fatal("駐車場所の保存に失敗して、エラーになるはず")
	}
	got, err := reservations.FindByID(ctx, "r1")
	if err != nil {
		t.Fatal(err)
	}
	if got.Status != entity.StatusInUse || got.DistanceKm != 0 {
		t.Errorf("返却の更新も取り消され、利用中のままのはず: %+v", got)
	}
	if _, err := locations.LatestByCar(ctx, "car-1"); err == nil {
		t.Error("位置も保存されていないはず")
	}
}
