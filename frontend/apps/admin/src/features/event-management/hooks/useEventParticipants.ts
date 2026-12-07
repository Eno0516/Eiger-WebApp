import { useQueryClient } from '@tanstack/react-query'
import {
  useListEventParticipants,
  useUpdateParticipantStatus,
  useBulkUpdateParticipants,
  useConfirmEvent,
  useListEvents,
  getListEventParticipantsQueryKey,
  getListEventsQueryKey,
} from '@eiger/gen'
import type { EventParticipant, ParticipantStatus, BulkParticipantUpdate } from '../types'

// イベント参加者の取得・ステータス変更・一括更新・確定をまとめたフック。
export function useEventParticipants(circleId: string, eventId: string) {
  const queryClient = useQueryClient()

  const { data, isLoading } = useListEventParticipants(eventId)
  const { data: events } = useListEvents(circleId)

  const invalidateParticipants = () => {
    if (eventId) {
      queryClient.invalidateQueries({ queryKey: getListEventParticipantsQueryKey(eventId) })
    }
  }

  const updateStatus = useUpdateParticipantStatus({
    mutation: { onSuccess: invalidateParticipants },
  })
  const bulk = useBulkUpdateParticipants({
    mutation: { onSuccess: invalidateParticipants },
  })
  const confirmEvent = useConfirmEvent({
    mutation: {
      onSuccess: () => {
        invalidateParticipants()
        if (circleId) {
          queryClient.invalidateQueries({ queryKey: getListEventsQueryKey(circleId) })
        }
      },
    },
  })

  const participants: EventParticipant[] = (data ?? []).map((p) => ({
    eventId: p.event_id,
    userId: p.user_id,
    status: p.status,
    joinedAt: p.created_at,
  }))

  const isConfirmed = (events ?? []).find((e) => e.id === eventId)?.confirmed_at != null

  const changeStatus = (userId: string, status: ParticipantStatus) => {
    if (!eventId) return
    updateStatus.mutate({ id: eventId, userId, data: { status } })
  }

  const bulkUpdate = (updates: BulkParticipantUpdate[]) => {
    if (!eventId) return
    bulk.mutate({
      id: eventId,
      data: { participants: updates.map((u) => ({ user_id: u.userId, status: u.status })) },
    })
  }

  const confirm = () => {
    if (!eventId) return
    confirmEvent.mutate({ id: eventId })
  }

  return { participants, isLoading, isConfirmed, changeStatus, bulkUpdate, confirm }
}
