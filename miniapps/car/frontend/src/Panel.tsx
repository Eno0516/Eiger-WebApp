import { Typography } from '@mui/material'

import { manifest } from './manifest'

// ミニアプリの入口の画面。本体の MiniAppHost が表示する。
// TODO(#10, #12, #16): 予約カレンダー・車の管理・位置共有を、pages/ 配下に作ってここから使う。
export function Panel() {
  return (
    <Typography variant="h5" component="h1">
      {manifest.name}
    </Typography>
  )
}
