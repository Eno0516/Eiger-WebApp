package event_test

import (
	"context"
	"errors"
	"testing"

	"github.com/enoro/eiger-webapp/backend/internal/domain/entity"
	. "github.com/enoro/eiger-webapp/backend/internal/usecase/event"
	"github.com/enoro/eiger-webapp/backend/pkg/apperrors"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// NOTE: mockEventRepo は create_event_test.go、mockEventParticipantRepo は
// confirm_event_test.go で定義済み。

func TestApplyEventUseCase_Execute(t *testing.T) {
	t.Run("正常系", func(t *testing.T) {
		t.Run("参加申請レコードが作成される", func(t *testing.T) {
			// Arrange
			eventRepo := &mockEventRepo{
				findByIDFn: func(_ context.Context, id string) (*entity.Event, error) {
					return &entity.Event{ID: id, CircleID: "circle-1", Title: "テストイベント"}, nil
				},
			}
			upsertCalled := 0
			participantRepo := &mockEventParticipantRepo{
				upsertFn: func(_ context.Context, p *entity.EventParticipant) error {
					upsertCalled++
					assert.Equal(t, "event-1", p.EventID)
					assert.Equal(t, "user-1", p.UserID)
					assert.Equal(t, entity.ParticipantStatusApplied, p.Status)
					return nil
				},
			}
			uc := NewApplyEventUseCase(eventRepo, participantRepo)

			// Act
			err := uc.Execute(context.Background(), ApplyEventInput{EventID: "event-1", UserID: "user-1"})

			// Assert
			require.NoError(t, err)
			assert.Equal(t, 1, upsertCalled)
		})
	})

	t.Run("異常系", func(t *testing.T) {
		t.Run("イベントが存在しない場合 ErrNotFound が返る", func(t *testing.T) {
			// Arrange
			eventRepo := &mockEventRepo{
				findByIDFn: func(_ context.Context, _ string) (*entity.Event, error) {
					return nil, apperrors.ErrNotFound
				},
			}
			uc := NewApplyEventUseCase(eventRepo, &mockEventParticipantRepo{})

			// Act / Assert
			err := uc.Execute(context.Background(), ApplyEventInput{EventID: "event-1", UserID: "user-1"})
			require.Error(t, err)
			assert.Equal(t, apperrors.KindNotFound, apperrors.KindOf(err))
		})

		t.Run("申請済みの場合 ErrConflict が返る", func(t *testing.T) {
			// Arrange
			eventRepo := &mockEventRepo{
				findByIDFn: func(_ context.Context, id string) (*entity.Event, error) {
					return &entity.Event{ID: id, CircleID: "circle-1", Title: "テストイベント"}, nil
				},
			}
			participantRepo := &mockEventParticipantRepo{
				findByEventAndUserFn: func(_ context.Context, eventID, userID string) (*entity.EventParticipant, error) {
					return &entity.EventParticipant{EventID: eventID, UserID: userID, Status: entity.ParticipantStatusApplied}, nil
				},
			}
			uc := NewApplyEventUseCase(eventRepo, participantRepo)

			// Act / Assert
			err := uc.Execute(context.Background(), ApplyEventInput{EventID: "event-1", UserID: "user-1"})
			require.Error(t, err)
			assert.Equal(t, apperrors.KindConflict, apperrors.KindOf(err))
		})

		t.Run("Upsert に失敗した場合エラーが返る", func(t *testing.T) {
			// Arrange
			upsertErr := errors.New("upsert failed")
			eventRepo := &mockEventRepo{
				findByIDFn: func(_ context.Context, id string) (*entity.Event, error) {
					return &entity.Event{ID: id, CircleID: "circle-1", Title: "テストイベント"}, nil
				},
			}
			participantRepo := &mockEventParticipantRepo{
				upsertFn: func(_ context.Context, _ *entity.EventParticipant) error {
					return upsertErr
				},
			}
			uc := NewApplyEventUseCase(eventRepo, participantRepo)

			// Act / Assert
			err := uc.Execute(context.Background(), ApplyEventInput{EventID: "event-1", UserID: "user-1"})
			require.Error(t, err)
			assert.ErrorIs(t, err, upsertErr)
		})
	})
}
