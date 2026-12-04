package memory_test

import (
	"testing"

	"github.com/enoro/eiger-webapp/miniapps/car/backend/internal/repository/memory"
	"github.com/enoro/eiger-webapp/miniapps/car/backend/internal/repository/repotest"
)

func TestReturnRecorder_契約(t *testing.T) {
	repotest.RunReturnRecorderContract(t, func(*testing.T) repotest.ReturnRepos {
		reservations := memory.NewReservationRepository()
		locations := memory.NewLocationReportRepository()
		return repotest.ReturnRepos{
			Recorder:     memory.NewReturnRecorder(reservations, locations),
			Reservations: reservations,
			Locations:    locations,
		}
	})
}
