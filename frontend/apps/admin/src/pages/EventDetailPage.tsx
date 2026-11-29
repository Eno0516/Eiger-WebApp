import { useParams } from 'react-router-dom'
import { ParticipantList, useEventParticipants } from '../features/event-management'

// /admin/circles/:id/events/:eventId
// 参加者管理（ステータス変更・ランダム選出・確定）を行う。
export function EventDetailPage() {
  const { id: circleId, eventId } = useParams<{ id: string; eventId: string }>()
  const { participants, isLoading, isConfirmed, changeStatus, bulkUpdate, confirm } =
    useEventParticipants(circleId ?? '', eventId ?? '')

  return (
    <ParticipantList
      participants={participants}
      isLoading={isLoading}
      isConfirmed={isConfirmed}
      onStatusChange={changeStatus}
      onRandomSelect={() => {}}
      onBulkUpdate={bulkUpdate}
      onConfirm={confirm}
    />
  )
}
