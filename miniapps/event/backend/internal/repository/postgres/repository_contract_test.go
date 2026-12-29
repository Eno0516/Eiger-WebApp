package postgres_test

import (
	"context"
	"testing"

	"github.com/enoro/eiger-webapp/miniapps/event/backend/internal/domain/entity"
	"github.com/enoro/eiger-webapp/miniapps/event/backend/internal/domain/repository"
	"github.com/enoro/eiger-webapp/miniapps/event/backend/internal/repository/postgres"
	"github.com/enoro/eiger-webapp/miniapps/event/backend/internal/repository/repotest"
	"github.com/enoro/eiger-webapp/miniapps/event/backend/internal/testutil/pgtest"
)

// memory 実装と同じ契約テストを、PostgreSQL 実装にも流す。
// EVENT_TEST_DATABASE_URL が未設定の場合は、スキップされる。

func TestEventRepository_契約(t *testing.T) {
	repotest.RunEventRepositoryContract(t, func(t *testing.T) repository.EventRepository {
		return postgres.NewEventRepository(pgtest.New(t))
	})
}

func TestDefaultQuestionRepository_契約(t *testing.T) {
	repotest.RunDefaultQuestionRepositoryContract(t, func(t *testing.T) repository.DefaultQuestionRepository {
		return postgres.NewDefaultQuestionRepository(pgtest.New(t))
	})
}

func TestEventQuestionRepository_契約(t *testing.T) {
	repotest.RunEventQuestionRepositoryContract(t, func(t *testing.T) repository.EventQuestionRepository {
		return postgres.NewEventQuestionRepository(pgtest.New(t))
	})
}

func TestParticipationRepository_契約(t *testing.T) {
	repotest.RunParticipationRepositoryContract(t, func(t *testing.T) (repository.ParticipationRepository, func(string)) {
		db := pgtest.New(t)
		seed := func(eventID string) {
			t.Helper()
			if _, err := db.Exec(context.Background(),
				`INSERT INTO event_events (id, circle_id, title, date) VALUES ($1, 'circle-1', 'イベント', '2026-12-24')`, eventID); err != nil {
				t.Fatal(err)
			}
		}
		return postgres.NewParticipationRepository(db), seed
	})
}

func TestAnnouncementRepository_契約(t *testing.T) {
	repotest.RunAnnouncementRepositoryContract(t, func(t *testing.T) (repository.AnnouncementRepository, func(string), func(string, entity.AnnouncementStatus)) {
		db := pgtest.New(t)
		seed := func(eventID string) {
			t.Helper()
			if _, err := db.Exec(context.Background(),
				`INSERT INTO event_events (id, circle_id, title, date) VALUES ($1, 'circle-1', 'イベント', '2026-12-24')`, eventID); err != nil {
				t.Fatal(err)
			}
		}
		force := func(id string, s entity.AnnouncementStatus) {
			t.Helper()
			if _, err := db.Exec(context.Background(), `UPDATE event_announcements SET status = $2 WHERE id = $1`, id, string(s)); err != nil {
				t.Fatal(err)
			}
		}
		return postgres.NewAnnouncementRepository(db), seed, force
	})
}

func TestAnnouncementRepository_送信の契約(t *testing.T) {
	repotest.RunAnnouncementDeliveryContract(t, func(t *testing.T) (repository.AnnouncementRepository, func(string), func(string, entity.AnnouncementStatus)) {
		db := pgtest.New(t)
		seed := func(eventID string) {
			t.Helper()
			if _, err := db.Exec(context.Background(),
				`INSERT INTO event_events (id, circle_id, title, date) VALUES ($1, 'circle-1', 'イベント', '2026-12-24')`, eventID); err != nil {
				t.Fatal(err)
			}
		}
		return postgres.NewAnnouncementRepository(db), seed, func(string, entity.AnnouncementStatus) {}
	})
}
