import { render, screen, fireEvent } from '@testing-library/react'
import { CreateEventForm } from './CreateEventForm'

describe('CreateEventForm', () => {
  describe('正常系', () => {
    it('正常入力で送信すると onSubmit が呼ばれる', () => {
      // Arrange
      const onSubmit = vi.fn()
      render(<CreateEventForm onSubmit={onSubmit} isSubmitting={false} />)
      fireEvent.change(screen.getByLabelText(/タイトル/), { target: { value: 'テストイベント' } })
      fireEvent.change(screen.getByLabelText(/日付/), { target: { value: '2026-06-01' } })

      // Act
      fireEvent.click(screen.getByRole('button', { name: '作成' }))

      // Assert
      expect(onSubmit).toHaveBeenCalledWith(
        expect.objectContaining({ title: 'テストイベント', date: '2026-06-01' })
      )
    })
  })

  describe('異常系', () => {
    it('title 未入力で送信するとバリデーションエラーが表示される', async () => {
      // Arrange
      render(<CreateEventForm onSubmit={vi.fn()} isSubmitting={false} />)
      fireEvent.change(screen.getByLabelText(/日付/), { target: { value: '2026-06-01' } })

      // Act
      fireEvent.click(screen.getByRole('button', { name: '作成' }))

      // Assert
      expect(screen.getByText('タイトルは必須です')).toBeInTheDocument()
    })

    it('date 未入力で送信するとバリデーションエラーが表示される', () => {
      // Arrange
      render(<CreateEventForm onSubmit={vi.fn()} isSubmitting={false} />)
      fireEvent.change(screen.getByLabelText(/タイトル/), { target: { value: 'テストイベント' } })

      // Act
      fireEvent.click(screen.getByRole('button', { name: '作成' }))

      // Assert
      expect(screen.getByText('日付は必須です')).toBeInTheDocument()
    })
  })
})
