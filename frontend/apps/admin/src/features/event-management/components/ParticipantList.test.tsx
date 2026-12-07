import { render, screen, fireEvent } from '@testing-library/react'
import { ParticipantList } from './ParticipantList'
import type { EventParticipant } from '../types'

const mockParticipants: EventParticipant[] = [
  { eventId: 'e1', userId: 'u1', status: 'applied', joinedAt: '' },
  { eventId: 'e1', userId: 'u2', status: 'confirmed', joinedAt: '' },
]

describe('ParticipantList', () => {
  describe('正常系', () => {
    it('参加者一覧が表示される', () => {
      // Arrange
      render(
        <ParticipantList
          participants={mockParticipants}
          isLoading={false}
          isConfirmed={false}
          onStatusChange={vi.fn()}
          onRandomSelect={vi.fn()}
          onBulkUpdate={vi.fn()}
          onConfirm={vi.fn()}
        />,
      )

      // Assert
      expect(screen.getByText('u1')).toBeInTheDocument()
      expect(screen.getByText('u2')).toBeInTheDocument()
    })

    it('ステータス変更時に onStatusChange が呼ばれる', () => {
      // Arrange
      const onStatusChange = vi.fn()
      render(
        <ParticipantList
          participants={mockParticipants}
          isLoading={false}
          isConfirmed={false}
          onStatusChange={onStatusChange}
          onRandomSelect={vi.fn()}
          onBulkUpdate={vi.fn()}
          onConfirm={vi.fn()}
        />,
      )

      // Act
      const select = screen.getByRole('combobox', { name: 'u1-status' })
      fireEvent.change(select, { target: { value: 'confirmed' } })

      // Assert
      expect(onStatusChange).toHaveBeenCalledWith('u1', 'confirmed')
    })

    it('ランダム選出で指定人数分が confirmed になる', () => {
      // Arrange
      const onBulkUpdate = vi.fn()
      render(
        <ParticipantList
          participants={mockParticipants}
          isLoading={false}
          isConfirmed={false}
          onStatusChange={vi.fn()}
          onRandomSelect={vi.fn()}
          onBulkUpdate={onBulkUpdate}
          onConfirm={vi.fn()}
        />,
      )

      // Act: 人数=1 でランダム選出ボタンを押す
      fireEvent.change(screen.getByLabelText('ランダム選出人数'), { target: { value: '1' } })
      fireEvent.click(screen.getByRole('button', { name: 'ランダム選出' }))

      // Assert: onBulkUpdate が1件の confirmed を含む配列で呼ばれること
      expect(onBulkUpdate).toHaveBeenCalledTimes(1)
      const updates = onBulkUpdate.mock.calls[0][0]
      expect(updates).toHaveLength(1)
      expect(updates[0]).toMatchObject({ status: 'confirmed' })
    })
  })

  describe('異常系', () => {
    it('確定済みのとき「確定」ボタンが非活性になる', () => {
      // Arrange
      render(
        <ParticipantList
          participants={mockParticipants}
          isLoading={false}
          isConfirmed={true}
          onStatusChange={vi.fn()}
          onRandomSelect={vi.fn()}
          onBulkUpdate={vi.fn()}
          onConfirm={vi.fn()}
        />,
      )

      // Assert
      expect(screen.getByRole('button', { name: '確定' })).toBeDisabled()
    })
  })
})
