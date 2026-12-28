import type { ComponentType } from 'react'
import { manifest as car, Panel as CarPanel } from '@eiger/car'
import { manifest as event, Panel as EventPanel } from '@eiger/event'

import { PLACEHOLDER_APPS, type LauncherApp } from '../../features/circle'
import type { MiniappHttpClient } from '../../features/miniapp'

// 本体が、すべてのミニアプリの Panel に渡すもの。ミニアプリは、このうち必要なものだけを props に取ればよい。
export type MiniappPanelProps = {
  circleId: string
  client: MiniappHttpClient
  isAdmin: boolean
}

export type MiniappEntry = {
  manifest: { id: string; name: string; description: string }
  Panel: ComponentType<MiniappPanelProps>
}

// ミニアプリの登録は、ここ 1 か所だけ。足すときは配列に 1 件足す。
const MINIAPPS: MiniappEntry[] = [
  { manifest: car, Panel: CarPanel },
  { manifest: event, Panel: EventPanel },
]

export function findMiniapp(id: string): MiniappEntry | undefined {
  return MINIAPPS.find((m) => m.manifest.id === id)
}

// ランチャーに並べるアプリ。登録済みは開ける状態で、未登録の予定のアプリは「準備中」で並べる。
export function launcherApps(): LauncherApp[] {
  const registered: LauncherApp[] = MINIAPPS.map(({ manifest }) => ({
    id: manifest.id,
    name: manifest.name,
    description: manifest.description,
    available: true,
  }))
  const upcoming = PLACEHOLDER_APPS.filter((p) => !MINIAPPS.some((m) => m.manifest.id === p.id))
  return [...registered, ...upcoming]
}
