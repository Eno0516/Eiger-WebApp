import { useParams } from 'react-router-dom'
import { EventPage as EventFeature, useEventPageData } from '../features/event'

// /circles/:circleId/events/:eventId
export function EventPage() {
  const { circleId, eventId } = useParams<{ circleId: string; eventId: string }>()
  const { isLoading, event, myStatus, confirmedMembers, apply, isApplying } = useEventPageData(
    circleId ?? '',
    eventId ?? '',
  )

  if (isLoading || !event) {
    return <div role="status" aria-label="読み込み中">Loading...</div>
  }

  return (
    <EventFeature
      event={event}
      myStatus={myStatus}
      confirmedMembers={confirmedMembers}
      isLoading={isApplying}
      onApply={apply}
    />
  )
}
