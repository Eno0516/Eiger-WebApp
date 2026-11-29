import { useState } from 'react'
import { useParams, useNavigate } from 'react-router-dom'
import { EventList, CreateEventForm, useEvents } from '../features/event-management'

// /admin/circles/:id/events
export function EventsPage() {
  const { id: circleId } = useParams<{ id: string }>()
  const navigate = useNavigate()
  const [isFormOpen, setIsFormOpen] = useState(false)
  const { events, isLoading, createEvent, isCreating } = useEvents(circleId ?? '')

  return (
    <div>
      <EventList
        events={events}
        isLoading={isLoading}
        onCreateClick={() => setIsFormOpen(true)}
        onDetailClick={(eventId) => navigate(`/admin/circles/${circleId}/events/${eventId}`)}
      />
      {isFormOpen && (
        <CreateEventForm
          onSubmit={(input) => createEvent(input, { onSuccess: () => setIsFormOpen(false) })}
          isSubmitting={isCreating}
        />
      )}
    </div>
  )
}
