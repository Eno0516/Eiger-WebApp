package event_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/enoro/eiger-webapp/backend/internal/domain/entity"
	. "github.com/enoro/eiger-webapp/backend/internal/usecase/event"
	"github.com/enoro/eiger-webapp/backend/pkg/apperrors"
)

// mockEventParticipantRepo は EventParticipantRepository の最小モック実装。
type mockEventParticipantRepo struct {
	upsertFn             func(ctx context.Context, p *entity.EventParticipant) error
	bulkUpsertFn         func(ctx context.Context, participants []*entity.EventParticipant) error
	findByEventFn        func(ctx context.Context, eventID string) ([]*entity.EventParticipant, error)
	findByEventAndUserFn func(ctx context.Context, eventID, userID string) (*entity.EventParticipant, error)
	findConfirmedFn      func(ctx context.Context, eventID string) ([]*entity.EventParticipant, error)
}

func (m *mockEventParticipantRepo) Upsert(ctx context.Context, p *entity.EventParticipant) error {
	if m.upsertFn != nil {
		return m.upsertFn(ctx, p)
	}
	return nil
}
func (m *mockEventParticipantRepo) BulkUpsert(ctx context.Context, participants []*entity.EventParticipant) error {
	if m.bulkUpsertFn != nil {
		return m.bulkUpsertFn(ctx, participants)
	}
	return nil
}
func (m *mockEventParticipantRepo) FindByEvent(ctx context.Context, eventID string) ([]*entity.EventParticipant, error) {
	if m.findByEventFn != nil {
		return m.findByEventFn(ctx, eventID)
	}
	return nil, nil
}
func (m *mockEventParticipantRepo) FindByEventAndUser(ctx context.Context, eventID, userID string) (*entity.EventParticipant, error) {
	if m.findByEventAndUserFn != nil {
		return m.findByEventAndUserFn(ctx, eventID, userID)
	}
	return nil, apperrors.ErrNotFound
}
func (m *mockEventParticipantRepo) FindConfirmedByEvent(ctx context.Context, eventID string) ([]*entity.EventParticipant, error) {
	if m.findConfirmedFn != nil {
		return m.findConfirmedFn(ctx, eventID)
	}
	return nil, nil
}

func TestConfirmEventUseCase_Execute(t *testing.T) {
	t.Run("正常系", func(t *testing.T) {
		t.Run("イベントが確定される", func(t *testing.T) {
			// Arrange
			eventDate := time.Now().Add(24 * time.Hour)
			eventRepo := &mockEventRepo{
				findByIDFn: func(_ context.Context, id string) (*entity.Event, error) {
					return &entity.Event{
						ID:       id,
						CircleID: "circle-1",
						Title:    "テストイベント",
						Date:     eventDate,
					}, nil
				},
			}
			participantRepo := &mockEventParticipantRepo{}
			uc := NewConfirmEventUseCase(eventRepo, participantRepo)

			// Act
			err := uc.Execute(context.Background(), ConfirmEventInput{EventID: "event-1"})

			// Assert
			require.NoError(t, err)
		})
	})

	t.Run("異常系", func(t *testing.T) {
		t.Run("確定済みの場合 ErrConflict が返る", func(t *testing.T) {
			// Arrange
			confirmedAt := time.Now()
			eventDate := time.Now().Add(24 * time.Hour)
			eventRepo := &mockEventRepo{
				findByIDFn: func(_ context.Context, id string) (*entity.Event, error) {
					return &entity.Event{
						ID:          id,
						CircleID:    "circle-1",
						Title:       "テストイベント",
						Date:        eventDate,
						ConfirmedAt: &confirmedAt,
					}, nil
				},
			}
			participantRepo := &mockEventParticipantRepo{}
			uc := NewConfirmEventUseCase(eventRepo, participantRepo)

			// Act
			err := uc.Execute(context.Background(), ConfirmEventInput{EventID: "event-1"})

			// Assert
			require.Error(t, err)
			assert.Equal(t, apperrors.KindConflict, apperrors.KindOf(err))
		})
	})
}
