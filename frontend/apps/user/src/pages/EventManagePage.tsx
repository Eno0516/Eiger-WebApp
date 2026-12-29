import { useMemo } from 'react'
import { useParams } from 'react-router-dom'
import { EventManagePanel } from '@eiger/event'

import { createMiniappClient } from '../features/miniapp'

// イベントの管理ページ(/events/:eventId/manage)。管理者かどうかは、サーバーが判定する。
export function EventManagePage() {
  const { eventId = '' } = useParams()
  const client = useMemo(() => createMiniappClient('event'), [])

  return <EventManagePanel eventId={eventId} client={client} />
}
