import { useState } from 'react'
import { useNavigate } from 'react-router-dom'
import { CircleList, CreateCircleForm, useCircles } from '../features/circle-management'

export function CirclesPage() {
  const navigate = useNavigate()
  const [isFormOpen, setIsFormOpen] = useState(false)
  const { circles, isLoading, createCircle, isCreating } = useCircles()

  return (
    <div>
      <CircleList
        circles={circles}
        isLoading={isLoading}
        onCreateClick={() => setIsFormOpen(true)}
        onDetailClick={(circleId) => navigate(`/admin/circles/${circleId}`)}
      />
      {isFormOpen && (
        <CreateCircleForm
          onSubmit={(input) => createCircle(input, { onSuccess: () => setIsFormOpen(false) })}
          isSubmitting={isCreating}
        />
      )}
    </div>
  )
}
