import { render, screen, fireEvent } from '@testing-library/react'
import { EventList } from './EventList'
import type { Event } from '../types'

const mockEvents: Event[] = [
  { id: 'e1', circleId: 'c1', title: '練習A', date: '2026-05-01', description: '', formId: null, liffUrl: '', lineGroupUrl: '', confirmedAt: null, createdAt: '' },
  { id: 'e2', circleId: 'c1', title: '練習B', date: '2026-05-08', description: '', formId: null, liffUrl: '', lineGroupUrl: '', confirmedAt: '2026-04-20T00:00:00Z', createdAt: '' },
]

describe('EventList', () => {
  describe('正常系', () => {
    it('イベント一覧が表示される', () => {
      // Arrange
      render(<EventList events={mockEvents} isLoading={false} onCreateClick={vi.fn()} onDetailClick={vi.fn()} />)

      // Assert
      expect(screen.getByText('練習A')).toBeInTheDocument()
      expect(screen.getByText('練習B')).toBeInTheDocument()
    })

    it('ローディング中はスピナーが表示される', () => {
      // Arrange（なし）
      // Act
      render(<EventList events={[]} isLoading={true} onCreateClick={vi.fn()} onDetailClick={vi.fn()} />)

      // Assert
      expect(screen.getByRole('status')).toBeInTheDocument()
    })

    it('「＋イベント作成」ボタン押下で onCreateClick が呼ばれる', () => {
      // Arrange
      const onCreateClick = vi.fn()
      render(<EventList events={mockEvents} isLoading={false} onCreateClick={onCreateClick} onDetailClick={vi.fn()} />)

      // Act
      fireEvent.click(screen.getByText('＋イベント作成'))

      // Assert
      expect(onCreateClick).toHaveBeenCalledTimes(1)
    })

    it('詳細ボタン押下で onDetailClick が eventId を渡して呼ばれる', () => {
      // Arrange
      const onDetailClick = vi.fn()
      render(<EventList events={mockEvents} isLoading={false} onCreateClick={vi.fn()} onDetailClick={onDetailClick} />)
      const detailButtons = screen.getAllByText('詳細')

      // Act
      fireEvent.click(detailButtons[0])

      // Assert
      expect(onDetailClick).toHaveBeenCalledWith('e1')
    })
  })
})
