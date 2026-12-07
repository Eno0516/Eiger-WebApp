import type { CircleMember, CircleRole } from '../types'

type Props = {
  members: CircleMember[]
  isLoading: boolean
  onRoleChange: (userId: string, role: CircleRole) => void
}

const ROLES: CircleRole[] = ['visitor', 'member', 'admin']

// メンバー一覧テーブル。各行にロール変更セレクトボックスを表示する。
export function MemberList({ members, isLoading, onRoleChange }: Props) {
  if (isLoading) {
    return <div role="status" aria-label="読み込み中">Loading...</div>
  }

  return (
    <table>
      <thead>
        <tr>
          <th>ユーザーID</th>
          <th>ロール</th>
          <th>参加日</th>
        </tr>
      </thead>
      <tbody>
        {members.map((member) => (
          <tr key={member.userId}>
            <td>{member.userId}</td>
            <td>
              <select
                aria-label={`${member.userId}-role`}
                value={member.role}
                onChange={(e) => onRoleChange(member.userId, e.target.value as CircleRole)}
              >
                {ROLES.map((role) => (
                  <option key={role} value={role}>{role}</option>
                ))}
              </select>
            </td>
            <td>{member.joinedAt}</td>
          </tr>
        ))}
      </tbody>
    </table>
  )
}
