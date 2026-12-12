package repotest

import (
	"context"
	"errors"
	"testing"

	"github.com/enoro/eiger-webapp/miniapps/car/backend/internal/domain"
	"github.com/enoro/eiger-webapp/miniapps/car/backend/internal/domain/entity"
	"github.com/enoro/eiger-webapp/miniapps/car/backend/internal/domain/repository"
	"github.com/enoro/eiger-webapp/miniapps/car/backend/internal/domain/valueobject"
)

// ReturnRepos は、ReturnRecorder の契約テストに必要な、同じ保存先を指す repository の組。
type ReturnRepos struct {
	Recorder     repository.ReturnRecorder
	Reservations repository.ReservationRepository
	Locations    repository.LocationReportRepository
}

// RunReturnRecorderContract は ReturnRecorder の契約テスト。
// newRepos は、呼ばれるたびに、空の保存先を指す組を返すこと。
func RunReturnRecorderContract(t *testing.T, newRepos func(t *testing.T) ReturnRepos) {
	ctx := context.Background()

	// 利用中の予約を保存し、それを返却した状態と、駐車場所の申告を作る。
	prepare := func(t *testing.T, repos ReturnRepos) (returned entity.Reservation, parking entity.LocationReport) {
		t.Helper()
		inUse := mk(t, spec{"r1", "car-1", "circle-1", "m1", 10, 12, entity.StatusInUse})
		if err := repos.Reservations.Save(ctx, inUse); err != nil {
			t.Fatal(err)
		}
		returned = inUse
		returned.Status = entity.StatusReturned
		returned.DistanceKm = 42
		returned.ReturnNote = "給油済み"
		returned.ReturnedAt = base.Add(12 * 60 * 60 * 1e9)

		link, err := valueobject.NewLocationLink("https://maps.app.goo.gl/AbCdEf123")
		if err != nil {
			t.Fatal(err)
		}
		parking = entity.LocationReport{
			CarID: "car-1", CircleID: "circle-1", ReservationID: "r1", MemberID: "m1",
			Link: link, Note: "駅前", ReportedAt: returned.ReturnedAt,
		}
		return returned, parking
	}

	t.Run("返却と駐車場所が、どちらも保存される", func(t *testing.T) {
		repos := newRepos(t)
		returned, parking := prepare(t, repos)

		if err := repos.Recorder.RecordReturn(ctx, returned, &parking); err != nil {
			t.Fatalf("記録できるはず: %v", err)
		}
		got, err := repos.Reservations.FindByID(ctx, "r1")
		if err != nil {
			t.Fatal(err)
		}
		if got.Status != entity.StatusReturned || got.DistanceKm != 42 || got.ReturnNote != "給油済み" || !got.ReturnedAt.Equal(returned.ReturnedAt) {
			t.Errorf("返却が保存されていない: %+v", got)
		}
		latest, err := repos.Locations.LatestByCar(ctx, "car-1")
		if err != nil || latest.Note != "駅前" {
			t.Errorf("駐車場所が保存されていない: %+v, %v", latest, err)
		}
	})

	t.Run("駐車場所がなければ、返却だけが保存される", func(t *testing.T) {
		repos := newRepos(t)
		returned, _ := prepare(t, repos)

		if err := repos.Recorder.RecordReturn(ctx, returned, nil); err != nil {
			t.Fatalf("記録できるはず: %v", err)
		}
		got, _ := repos.Reservations.FindByID(ctx, "r1")
		if got.Status != entity.StatusReturned {
			t.Errorf("返却が保存されていない: %+v", got)
		}
		if _, err := repos.Locations.LatestByCar(ctx, "car-1"); !errors.Is(err, domain.ErrNotFound) {
			t.Errorf("位置は保存されないはず: %v", err)
		}
	})
}
