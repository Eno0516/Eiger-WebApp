import { useCallback, useState } from 'react'
import { useApplyCircle } from '@eiger/gen'
import type { MembershipStatus } from '../types'

const STORAGE_KEY = 'eiger.circleMemberships'

type Memberships = Record<string, MembershipStatus>

function load(): Memberships {
  try {
    const raw = JSON.parse(window.localStorage.getItem(STORAGE_KEY) ?? '{}')
    if (typeof raw !== 'object' || raw === null) return {}
    const result: Memberships = {}
    for (const [id, status] of Object.entries(raw)) {
      if (status === 'pending' || status === 'member') result[id] = status
    }
    return result
  } catch {
    return {}
  }
}

// 自分のサークル参加状況と、参加申請をまとめたフック。
//
// TODO: 「自分の参加状況」を返す API（例: GET /me/circles）がまだ無いため、
//       申請済み・参加済みの状態はこの端末の localStorage に持つ仮実装。
//       API ができたら、この中身だけを差し替える（画面側は statusOf / apply だけを使う）。
//       動作確認では localStorage の 'eiger.circleMemberships' に {"<circleId>":"member"} を入れると
//       参加済みとして扱える。
export function useCircleMemberships() {
  const [memberships, setMemberships] = useState<Memberships>(load)
  const applyMutation = useApplyCircle()

  const statusOf = useCallback(
    (circleId: string): MembershipStatus => memberships[circleId] ?? 'none',
    [memberships],
  )

  const apply = useCallback(
    (circleId: string) => {
      applyMutation.mutate(
        { id: circleId },
        {
          onSuccess: () => {
            const next = { ...load(), [circleId]: 'pending' as const }
            window.localStorage.setItem(STORAGE_KEY, JSON.stringify(next))
            setMemberships(next)
          },
        },
      )
    },
    [applyMutation],
  )

  return { statusOf, apply, isApplying: applyMutation.isPending }
}
