import { useCallback } from 'react'
import { useQueryClient } from '@tanstack/react-query'
import { getListMyCirclesQueryKey, useApplyCircle, useListMyCircles } from '@eiger/gen'
import type { MembershipStatus } from '../types'

// API の立場（role）を、画面用の状態にする。admin も、サークルに入れるので member として扱う。
function toStatus(role: string | undefined): MembershipStatus {
  if (role === 'visitor') return 'pending'
  if (role === 'member' || role === 'admin') return 'member'
  return 'none'
}

// 自分のサークル参加状況と、参加申請をまとめたフック。
// 参加状況はサーバー（GET /me/circles）が持つ。申請が成功したら取り直す。
export function useCircleMemberships() {
  const queryClient = useQueryClient()
  const { data, isLoading } = useListMyCircles()
  const applyMutation = useApplyCircle()

  const statusOf = useCallback(
    (circleId: string): MembershipStatus => toStatus(data?.find((m) => m.circle_id === circleId)?.role),
    [data],
  )

  const isAdminOf = useCallback(
    (circleId: string): boolean => data?.find((m) => m.circle_id === circleId)?.role === 'admin',
    [data],
  )

  const apply = useCallback(
    (circleId: string) => {
      applyMutation.mutate(
        { id: circleId },
        {
          onSuccess: () => {
            void queryClient.invalidateQueries({ queryKey: getListMyCirclesQueryKey() })
          },
        },
      )
    },
    [applyMutation, queryClient],
  )

  return { statusOf, isAdminOf, apply, isApplying: applyMutation.isPending, isLoading }
}
