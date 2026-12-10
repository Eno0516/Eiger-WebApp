import { useListCircles } from '@eiger/gen'
import type { HomeCircle } from '../types'

// ホーム画面に並べるサークル一覧（名前順）を返す。
export function useHomeCircles() {
  const { data, isLoading } = useListCircles()

  const circles: HomeCircle[] = (data ?? [])
    .map((c) => ({ id: c.id, name: c.name, description: c.description }))
    .sort((a, b) => a.name.localeCompare(b.name, 'ja'))

  return { circles, isLoading }
}
