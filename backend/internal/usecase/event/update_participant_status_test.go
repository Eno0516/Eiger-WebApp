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

// NOTE: mockEventParticipantRepo は confirm_event_test.go で定義済み。

func TestUpdateParticipantStatusUseCase_Execute(t *testing.T) {
	t.Run("正常系", func(t *testing.T) {
		t.Run("ステータスが更新される", func(t *testing.T) {
			// Arrange
			upsertCalled := 0
			participantRepo := &mockEventParticipantRepo{
				upsertFn: func(_ context.Context, p *entity.EventParticipant) error {
					upsertCalled++
					assert.Equal(t, "event-1", p.EventID)
					assert.Equal(t, "user-1", p.UserID)
					assert.Equal(t, entity.ParticipantStatusConfirmed, p.Status)
					return nil
				},
			}
			uc := NewUpdateParticipantStatusUseCase(participantRepo)

			// Act
			err := uc.Execute(context.Background(), UpdateParticipantStatusInput{
				EventID: "event-1",
				UserID:  "user-1",
				Status:  entity.ParticipantStatusConfirmed,
			})

			// Assert
			require.NoError(t, err)
			assert.Equal(t, 1, upsertCalled)
		})
	})

	t.Run("異常系", func(t *testing.T) {
		t.Run("不正なステータスの場合 ErrBadRequest が返る", func(t *testing.T) {
			// Arrange
			participantRepo := &mockEventParticipantRepo{}
			uc := NewUpdateParticipantStatusUseCase(participantRepo)

			// Act / Assert
			err := uc.Execute(context.Background(), UpdateParticipantStatusInput{
				EventID: "event-1",
				UserID:  "user-1",
				Status:  entity.ParticipantStatus("invalid"),
			})
			require.Error(t, err)
			assert.Equal(t, apperrors.KindInvalid, apperrors.KindOf(err))
		})

		t.Run("Upsert に失敗した場合エラーが返る", func(t *testing.T) {
			// Arrange
			upsertErr := errors.New("upsert failed")
			participantRepo := &mockEventParticipantRepo{
				upsertFn: func(_ context.Context, _ *entity.EventParticipant) error {
					return upsertErr
				},
			}
			uc := NewUpdateParticipantStatusUseCase(participantRepo)

			// Act / Assert
			err := uc.Execute(context.Background(), UpdateParticipantStatusInput{
				EventID: "event-1",
				UserID:  "user-1",
				Status:  entity.ParticipantStatusConfirmed,
			})
			require.Error(t, err)
			assert.ErrorIs(t, err, upsertErr)
		})
	})
}
