import { render, screen } from '@testing-library/react'
import { EventPage } from './EventPage'
import type { EventDetail } from '../types'

const mockEvent: EventDetail = {
  id: 'e1', circleId: 'c1', title: '練習A', date: '2026-05-01',
  description: '説明', liffUrl: 'https://liff.line.me/xxx', lineGroupUrl: 'https://line.me/R/ti/g/xxx', confirmedAt: null,
}

describe('EventPage', () => {
  describe('正常系', () => {
    it('イベント基本情報が表示される', () => {
      // Arrange
      render(<EventPage event={mockEvent} myStatus="none" confirmedMembers={[]} isLoading={false} onApply={vi.fn()} />)

      // Assert
      expect(screen.getByText('練習A')).toBeInTheDocument()
      expect(screen.getByText('2026-05-01')).toBeInTheDocument()
    })

    it('myStatus=none のとき「フォームに回答する」ボタンが表示される', () => {
      // Arrange（なし）
      // Act
      render(<EventPage event={mockEvent} myStatus="none" confirmedMembers={[]} isLoading={false} onApply={vi.fn()} />)

      // Assert
      expect(screen.getByRole('button', { name: 'フォームに回答する' })).toBeInTheDocument()
    })

    it('myStatus=applied のとき「審査中」バッジが表示される', () => {
      // Arrange（なし）
      // Act
      render(<EventPage event={mockEvent} myStatus="applied" confirmedMembers={[]} isLoading={false} onApply={vi.fn()} />)

      // Assert
      expect(screen.getByText('審査中')).toBeInTheDocument()
    })

    it('myStatus=applied のとき「フォームに回答する」ボタンは表示されない', () => {
      // Arrange（なし）
      // Act
      render(<EventPage event={mockEvent} myStatus="applied" confirmedMembers={[]} isLoading={false} onApply={vi.fn()} />)

      // Assert
      expect(screen.queryByRole('button', { name: 'フォームに回答する' })).not.toBeInTheDocument()
    })

    it('myStatus=confirmed のとき参加メンバー一覧が表示される', () => {
      // Arrange
      const confirmedEvent = { ...mockEvent, confirmedAt: '2026-05-01T00:00:00Z' }

      // Act
      render(
        <EventPage
          event={confirmedEvent}
          myStatus="confirmed"
          confirmedMembers={[{ userId: 'u1' }]}
          isLoading={false}
          onApply={vi.fn()}
        />
      )

      // Assert
      expect(screen.getByText('u1')).toBeInTheDocument()
    })

    it('myStatus=confirmed かつイベント確定済みのとき LINE グループへのリンクが表示される', () => {
      // Arrange
      const confirmedEvent = { ...mockEvent, confirmedAt: '2026-05-01T00:00:00Z' }

      // Act
      render(
        <EventPage
          event={confirmedEvent}
          myStatus="confirmed"
          confirmedMembers={[{ userId: 'u1' }]}
          isLoading={false}
          onApply={vi.fn()}
        />
      )

      // Assert
      expect(screen.getByRole('link', { name: 'LINE グループに参加する' })).toBeInTheDocument()
    })

    it('myStatus=rejected のとき「今回は参加できません」が表示される', () => {
      // Arrange（なし）
      // Act
      render(<EventPage event={mockEvent} myStatus="rejected" confirmedMembers={[]} isLoading={false} onApply={vi.fn()} />)

      // Assert
      expect(screen.getByText('今回は参加できません')).toBeInTheDocument()
    })
  })
})

