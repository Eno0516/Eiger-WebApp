import Stack from '@mui/material/Stack'
import Typography from '@mui/material/Typography'

import type { CarHttpClient } from './features/reservation'
import { manifest } from './manifest'
import { LocationsPage } from './pages/locations'
import { ReservationsPage } from './pages/reservations'

export type PanelProps = {
  /** 表示するサークル。 */
  circleId: string
  /** 本体が用意する HTTP クライアント（認証・ベース URL は本体の責務）。 */
  client: CarHttpClient
}

// ミニアプリの入口の画面。本体の MiniAppHost が表示する。
// TODO(#12): 車の管理を、pages/ 配下に作ってここから使う。
export function Panel({ circleId, client }: PanelProps) {
  return (
    <Stack spacing={2}>
      <Typography variant="h5" component="h1">
        {manifest.name}
      </Typography>
      <ReservationsPage circleId={circleId} client={client} />
      <LocationsPage circleId={circleId} client={client} />
    </Stack>
  )
}
