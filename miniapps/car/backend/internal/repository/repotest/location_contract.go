package repotest

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/enoro/eiger-webapp/miniapps/car/backend/internal/domain"
	"github.com/enoro/eiger-webapp/miniapps/car/backend/internal/domain/entity"
	"github.com/enoro/eiger-webapp/miniapps/car/backend/internal/domain/repository"
	"github.com/enoro/eiger-webapp/miniapps/car/backend/internal/domain/valueobject"
)

// RunLocationReportRepositoryContract は LocationReportRepository の契約テスト。
// newRepo は、呼ばれるたびに、空の repository を返すこと。
func RunLocationReportRepositoryContract(t *testing.T, newRepo func(t *testing.T) repository.LocationReportRepository) {
	ctx := context.Background()
	report := func(t *testing.T, carID, note string, atHour int) entity.LocationReport {
		t.Helper()
		link, err := valueobject.NewLocationLink("https://maps.app.goo.gl/AbCdEf123")
		if err != nil {
			t.Fatal(err)
		}
		return entity.LocationReport{
			CarID: carID, CircleID: "circle-1", ReservationID: "r1", MemberID: "m1",
			Link: link, Note: note, ReportedAt: base.Add(time.Duration(atHour) * time.Hour),
		}
	}

	t.Run("保存した申告を、最新の申告として取得できる", func(t *testing.T) {
		repo := newRepo(t)
		if err := repo.Save(ctx, report(t, "car-1", "駅前", 10)); err != nil {
			t.Fatal(err)
		}
		got, err := repo.LatestByCar(ctx, "car-1")
		if err != nil {
			t.Fatal(err)
		}
		want := report(t, "car-1", "駅前", 10)
		if got.CarID != want.CarID || got.CircleID != want.CircleID || got.ReservationID != want.ReservationID ||
			got.MemberID != want.MemberID || got.Link.String() != want.Link.String() || got.Note != "駅前" || !got.ReportedAt.Equal(want.ReportedAt) {
			t.Errorf("保存した内容と一致しない: %+v", got)
		}
	})

	t.Run("申告がない車は ErrNotFound になる", func(t *testing.T) {
		if _, err := newRepo(t).LatestByCar(ctx, "car-1"); !errors.Is(err, domain.ErrNotFound) {
			t.Errorf("ErrNotFound を期待: %v", err)
		}
	})

	t.Run("申告時刻が新しい方が、最新になる(保存の順ではない)", func(t *testing.T) {
		repo := newRepo(t)
		_ = repo.Save(ctx, report(t, "car-1", "新しい", 12))
		_ = repo.Save(ctx, report(t, "car-1", "古い", 10))
		got, _ := repo.LatestByCar(ctx, "car-1")
		if got.Note != "新しい" {
			t.Errorf("時刻が新しい方のはず: %q", got.Note)
		}
	})

	t.Run("申告時刻が同じなら、後から保存した方が最新になる", func(t *testing.T) {
		repo := newRepo(t)
		_ = repo.Save(ctx, report(t, "car-1", "先", 10))
		_ = repo.Save(ctx, report(t, "car-1", "後", 10))
		got, _ := repo.LatestByCar(ctx, "car-1")
		if got.Note != "後" {
			t.Errorf("後から保存した方のはず: %q", got.Note)
		}
	})

	t.Run("別の車の申告は混ざらない", func(t *testing.T) {
		repo := newRepo(t)
		_ = repo.Save(ctx, report(t, "car-2", "別の車", 12))
		if _, err := repo.LatestByCar(ctx, "car-1"); !errors.Is(err, domain.ErrNotFound) {
			t.Errorf("car-1 は申告なしのはず: %v", err)
		}
	})
}
