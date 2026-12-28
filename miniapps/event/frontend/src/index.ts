// 本体に公開するのは、manifest と Panel と、イベントのページの入口(EventDetailPanel)だけ。
// 型は、これらに渡す props の説明として添える。
export { manifest } from './manifest'
export { Panel } from './Panel'
export type { PanelProps } from './Panel'
export { EventDetailPanel } from './EventDetailPanel'
export type { EventDetailPanelProps } from './EventDetailPanel'
export type { EventHttpClient } from './features/event'
