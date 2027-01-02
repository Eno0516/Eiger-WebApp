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

func TestBulkUpdateParticipantsUseCase_Execute(t *testing.T) {
	t.Run("正常系", func(t *testing.T) {
		t.Run("複数ユーザーのステータスが一括更新される", func(t *testing.T) {
			// Arrange
			bulkCalled := 0
			participantRepo := &mockEventParticipantRepo{
				bulkUpsertFn: func(_ context.Context, participants []*entity.EventParticipant) error {
					bulkCalled++
					require.Len(t, participants, 2)
					assert.Equal(t, "event-1", participants[0].EventID)
					assert.Equal(t, entity.ParticipantStatusConfirmed, participants[0].Status)
					assert.Equal(t, entity.ParticipantStatusRejected, participants[1].Status)
					return nil
				},
			}
			uc := NewBulkUpdateParticipantsUseCase(participantRepo)

			// Act
			err := uc.Execute(context.Background(), BulkUpdateParticipantsInput{
				EventID: "event-1",
				Participant: []BulkParticipantUpdate{
					{UserID: "user-1", Status: entity.ParticipantStatusConfirmed},
					{UserID: "user-2", Status: entity.ParticipantStatusRejected},
				},
			})

			// Assert
			require.NoError(t, err)
			assert.Equal(t, 1, bulkCalled)
		})
	})

	t.Run("異常系", func(t *testing.T) {
		t.Run("不正なステータスが含まれる場合 ErrBadRequest が返る", func(t *testing.T) {
			// Arrange
			participantRepo := &mockEventParticipantRepo{}
			uc := NewBulkUpdateParticipantsUseCase(participantRepo)

			// Act / Assert
			err := uc.Execute(context.Background(), BulkUpdateParticipantsInput{
				EventID: "event-1",
				Participant: []BulkParticipantUpdate{
					{UserID: "user-1", Status: entity.ParticipantStatus("invalid")},
				},
			})
			require.Error(t, err)
			assert.Equal(t, apperrors.KindInvalid, apperrors.KindOf(err))
		})

		t.Run("BulkUpsert に失敗した場合エラーが返る", func(t *testing.T) {
			// Arrange
			bulkErr := errors.New("bulk upsert failed")
			participantRepo := &mockEventParticipantRepo{
				bulkUpsertFn: func(_ context.Context, _ []*entity.EventParticipant) error {
					return bulkErr
				},
			}
			uc := NewBulkUpdateParticipantsUseCase(participantRepo)

			// Act / Assert
			err := uc.Execute(context.Background(), BulkUpdateParticipantsInput{
				EventID: "event-1",
				Participant: []BulkParticipantUpdate{
					{UserID: "user-1", Status: entity.ParticipantStatusConfirmed},
				},
			})
			require.Error(t, err)
			assert.ErrorIs(t, err, bulkErr)
		})
	})
}
