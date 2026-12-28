import { useMemo } from 'react'
import { useParams } from 'react-router-dom'
import { EventDetailPanel } from '@eiger/event'

import { createMiniappClient } from '../features/miniapp'

// グループに共有するイベントの URL(/events/:eventId)。ログインとメンバーの確認は、ルートのガードとサーバーが行う。
export function EventDetailPage() {
  const { eventId = '' } = useParams()
  const client = useMemo(() => createMiniappClient('event'), [])

  return <EventDetailPanel eventId={eventId} client={client} />
}
