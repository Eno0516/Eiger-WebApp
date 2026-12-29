package memory_test

import (
	"testing"

	"github.com/enoro/eiger-webapp/miniapps/event/backend/internal/domain/entity"
	"github.com/enoro/eiger-webapp/miniapps/event/backend/internal/domain/repository"
	"github.com/enoro/eiger-webapp/miniapps/event/backend/internal/repository/memory"
	"github.com/enoro/eiger-webapp/miniapps/event/backend/internal/repository/repotest"
)

func TestEventRepository_契約(t *testing.T) {
	repotest.RunEventRepositoryContract(t, func(*testing.T) repository.EventRepository {
		return memory.NewEventRepository()
	})
}

func TestDefaultQuestionRepository_契約(t *testing.T) {
	repotest.RunDefaultQuestionRepositoryContract(t, func(*testing.T) repository.DefaultQuestionRepository {
		return memory.NewDefaultQuestionRepository()
	})
}

func TestEventQuestionRepository_契約(t *testing.T) {
	repotest.RunEventQuestionRepositoryContract(t, func(*testing.T) repository.EventQuestionRepository {
		return memory.NewEventQuestionRepository()
	})
}

func TestParticipationRepository_契約(t *testing.T) {
	repotest.RunParticipationRepositoryContract(t, func(*testing.T) (repository.ParticipationRepository, func(string)) {
		return memory.NewParticipationRepository(), func(string) {}
	})
}

func TestAnnouncementRepository_契約(t *testing.T) {
	repotest.RunAnnouncementRepositoryContract(t, func(*testing.T) (repository.AnnouncementRepository, func(string), func(string, entity.AnnouncementStatus)) {
		repo := memory.NewAnnouncementRepository()
		return repo, func(string) {}, repo.ForceStatus
	})
}

func TestAnnouncementRepository_送信の契約(t *testing.T) {
	repotest.RunAnnouncementDeliveryContract(t, func(*testing.T) (repository.AnnouncementRepository, func(string), func(string, entity.AnnouncementStatus)) {
		repo := memory.NewAnnouncementRepository()
		return repo, func(string) {}, repo.ForceStatus
	})
}
