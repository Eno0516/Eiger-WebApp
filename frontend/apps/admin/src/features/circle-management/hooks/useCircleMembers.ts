import { useQueryClient } from '@tanstack/react-query'
import { useGetCircleMembers, useUpdateCircleMemberRole, getGetCircleMembersQueryKey } from '@eiger/gen'
import type { CircleMember, CircleRole } from '../types'

// サークルメンバー一覧の取得とロール変更をまとめたフック。
export function useCircleMembers(circleId: string) {
  const queryClient = useQueryClient()
  const { data, isLoading } = useGetCircleMembers(circleId)

  const updateRole = useUpdateCircleMemberRole({
    mutation: {
      onSuccess: () => {
        if (circleId) {
          queryClient.invalidateQueries({ queryKey: getGetCircleMembersQueryKey(circleId) })
        }
      },
    },
  })

  const members: CircleMember[] = (data ?? []).map((member) => ({
    circleId: member.circle_id,
    userId: member.user_id,
    role: member.role,
    joinedAt: member.joined_at,
  }))

  const changeRole = (userId: string, role: CircleRole) => {
    if (!circleId) return
    updateRole.mutate({ id: circleId, userId, data: { role } })
  }

  return { members, isLoading, changeRole }
}
