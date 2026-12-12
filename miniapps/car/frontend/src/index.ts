// 本体に公開するのは、manifest と Panel だけ（型は Panel に渡す props の説明として添える）。
export { manifest } from './manifest'
export { Panel } from './Panel'
export type { PanelProps } from './Panel'
export type { CarHttpClient } from './features/reservation'
