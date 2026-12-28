package memory_test

import (
	"testing"

	"github.com/enoro/eiger-webapp/miniapps/car/backend/internal/domain/repository"
	"github.com/enoro/eiger-webapp/miniapps/car/backend/internal/repository/memory"
	"github.com/enoro/eiger-webapp/miniapps/car/backend/internal/repository/repotest"
)

func TestCarRepository_契約(t *testing.T) {
	repotest.RunCarRepositoryContract(t, func(*testing.T) repository.CarRepository {
		return memory.NewCarRepository()
	})
}

func TestLocationReportRepository_契約(t *testing.T) {
	repotest.RunLocationReportRepositoryContract(t, func(*testing.T) repository.LocationReportRepository {
		return memory.NewLocationReportRepository()
	})
}

func TestWaitlistRepository_契約(t *testing.T) {
	repotest.RunWaitlistRepositoryContract(t, func(*testing.T) repository.WaitlistRepository {
		return memory.NewWaitlistRepository()
	})
}
