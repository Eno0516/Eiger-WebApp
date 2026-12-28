import Stack from '@mui/material/Stack'
import Typography from '@mui/material/Typography'

import type { EventHttpClient } from './features/event'
import { manifest } from './manifest'
import { EventsPage } from './pages/events'

export type PanelProps = {
  /** 表示するサークル。 */
  circleId: string
  /** 本体が用意する HTTP クライアント(認証・ベース URL は本体の責務)。 */
  client: EventHttpClient
  /** そのサークルの管理者か。管理者にだけ、作成フォームなどを出す(権限の判定は、サーバーでも行う)。 */
  isAdmin?: boolean
}

// ミニアプリの入口の画面。本体の MiniAppHost が表示する。
export function Panel({ circleId, client, isAdmin = false }: PanelProps) {
  return (
    <Stack spacing={2}>
      <Typography variant="h5" component="h1">
        {manifest.name}
      </Typography>
      <EventsPage circleId={circleId} client={client} isAdmin={isAdmin} />
    </Stack>
  )
}
