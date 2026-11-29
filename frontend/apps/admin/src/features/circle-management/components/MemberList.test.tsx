import { render, screen, fireEvent } from '@testing-library/react'
import { MemberList } from './MemberList'
import type { CircleMember } from '../types'

const mockMembers: CircleMember[] = [
  { circleId: 'c1', userId: 'u1', role: 'member', joinedAt: '' },
  { circleId: 'c1', userId: 'u2', role: 'visitor', joinedAt: '' },
]

describe('MemberList', () => {
  describe('正常系', () => {
    it('メンバー一覧が表示される', () => {
      // Arrange
      render(<MemberList members={mockMembers} isLoading={false} onRoleChange={vi.fn()} />)

      // Assert
      expect(screen.getByText('u1')).toBeInTheDocument()
      expect(screen.getByText('u2')).toBeInTheDocument()
    })

    it('ロール変更時に onRoleChange が呼ばれる', () => {
      // Arrange
      const onRoleChange = vi.fn()
      render(<MemberList members={mockMembers} isLoading={false} onRoleChange={onRoleChange} />)

      // Act
      const select = screen.getByRole('combobox', { name: 'u1-role' })
      fireEvent.change(select, { target: { value: 'admin' } })

      // Assert
      expect(onRoleChange).toHaveBeenCalledWith('u1', 'admin')
    })
  })
})
