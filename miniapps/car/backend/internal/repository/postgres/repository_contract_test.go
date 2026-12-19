package postgres_test

import (
	"testing"

	"github.com/enoro/eiger-webapp/miniapps/car/backend/internal/domain/repository"
	"github.com/enoro/eiger-webapp/miniapps/car/backend/internal/repository/postgres"
	"github.com/enoro/eiger-webapp/miniapps/car/backend/internal/repository/repotest"
	"github.com/enoro/eiger-webapp/miniapps/car/backend/internal/testutil/pgtest"
)

// memory 実装と同じ契約テストを、PostgreSQL 実装にも流す。
// CAR_TEST_DATABASE_URL が未設定の場合は、スキップされる。

func TestCarRepository_契約(t *testing.T) {
	repotest.RunCarRepositoryContract(t, func(t *testing.T) repository.CarRepository {
		return postgres.NewCarRepository(pgtest.New(t))
	})
}

func TestReservationRepository_契約(t *testing.T) {
	repotest.RunReservationRepositoryContract(t, func(t *testing.T) repository.ReservationRepository {
		return postgres.NewReservationRepository(pgtest.New(t))
	})
}

func TestLocationReportRepository_契約(t *testing.T) {
	repotest.RunLocationReportRepositoryContract(t, func(t *testing.T) repository.LocationReportRepository {
		return postgres.NewLocationReportRepository(pgtest.New(t))
	})
}

func TestWaitlistRepository_契約(t *testing.T) {
	repotest.RunWaitlistRepositoryContract(t, func(t *testing.T) repository.WaitlistRepository {
		return postgres.NewWaitlistRepository(pgtest.New(t))
	})
}
