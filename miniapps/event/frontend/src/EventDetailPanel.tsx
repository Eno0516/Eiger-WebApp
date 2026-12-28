import type { EventHttpClient } from './features/event'
import { EventDetailPage } from './pages/eventDetail'

export type EventDetailPanelProps = {
  /** 表示するイベント(グループに共有する URL の ID)。 */
  eventId: string
  /** 本体が用意する HTTP クライアント(認証・ベース URL は本体の責務)。 */
  client: EventHttpClient
}

// イベントのページの入口。本体が /events/:eventId のルートに 1 か所だけ登録する。
export function EventDetailPanel({ eventId, client }: EventDetailPanelProps) {
  return <EventDetailPage eventId={eventId} client={client} />
}
