import type { EventHttpClient } from './features/event'
import { EventManagePage } from './pages/eventManage'

export type EventManagePanelProps = {
  /** 管理するイベント。 */
  eventId: string
  /** 本体が用意する HTTP クライアント(認証・ベース URL は本体の責務)。 */
  client: EventHttpClient
}

// イベントの管理ページの入口。本体が /events/:eventId/manage のルートに 1 か所だけ登録する。管理者かどうかは、サーバーが判定する。
export function EventManagePanel({ eventId, client }: EventManagePanelProps) {
  return <EventManagePage eventId={eventId} client={client} />
}
