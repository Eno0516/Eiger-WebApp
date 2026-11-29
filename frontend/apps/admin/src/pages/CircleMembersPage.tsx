import { useParams } from 'react-router-dom'
import { MemberList, useCircleMembers } from '../features/circle-management'

// /admin/circles/:id/members
export function CircleMembersPage() {
  const { id: circleId } = useParams<{ id: string }>()
  const { members, isLoading, changeRole } = useCircleMembers(circleId ?? '')

  return <MemberList members={members} isLoading={isLoading} onRoleChange={changeRole} />
}
