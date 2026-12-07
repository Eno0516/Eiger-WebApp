import { render, screen, fireEvent } from '@testing-library/react'
import { CircleList } from './CircleList'
import type { Circle } from '../types'

const mockCircles: Circle[] = [
  { id: '1', name: 'サークルA', description: '説明A', applicationFormUrl: '', createdAt: '', updatedAt: '' },
  { id: '2', name: 'サークルB', description: '説明B', applicationFormUrl: '', createdAt: '', updatedAt: '' },
]

describe('CircleList', () => {
  describe('正常系', () => {
    it('サークル一覧が表示される', () => {
      // Arrange
      render(<CircleList circles={mockCircles} isLoading={false} onCreateClick={vi.fn()} onDetailClick={vi.fn()} />)

      // Assert
      expect(screen.getByText('サークルA')).toBeInTheDocument()
      expect(screen.getByText('サークルB')).toBeInTheDocument()
    })

    it('ローディング中はスピナーが表示される', () => {
      // Arrange / Assert
      render(<CircleList circles={[]} isLoading={true} onCreateClick={vi.fn()} onDetailClick={vi.fn()} />)
      expect(screen.getByRole('status')).toBeInTheDocument()
    })

    it('「＋サークル作成」ボタン押下で onCreateClick が呼ばれる', () => {
      // Arrange
      const onCreateClick = vi.fn()
      render(<CircleList circles={mockCircles} isLoading={false} onCreateClick={onCreateClick} onDetailClick={vi.fn()} />)

      // Act
      fireEvent.click(screen.getByText('＋サークル作成'))

      // Assert
      expect(onCreateClick).toHaveBeenCalledTimes(1)
    })

    it('詳細ボタン押下で onDetailClick が circleId を渡して呼ばれる', () => {
      // Arrange
      const onDetailClick = vi.fn()
      render(<CircleList circles={mockCircles} isLoading={false} onCreateClick={vi.fn()} onDetailClick={onDetailClick} />)

      // Act
      const detailButtons = screen.getAllByText('詳細')
      fireEvent.click(detailButtons[0])

      // Assert
      expect(onDetailClick).toHaveBeenCalledWith('1')
    })
  })
})
