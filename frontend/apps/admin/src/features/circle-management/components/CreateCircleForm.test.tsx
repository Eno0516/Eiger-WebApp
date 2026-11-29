import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { CreateCircleForm } from './CreateCircleForm'

describe('CreateCircleForm', () => {
  describe('正常系', () => {
    it('正常入力で送信すると onSubmit が呼ばれる', async () => {
      // Arrange
      const onSubmit = vi.fn()
      render(<CreateCircleForm onSubmit={onSubmit} isSubmitting={false} />)

      // Act
      await userEvent.type(screen.getByLabelText(/サークル名/), 'テストサークル')
      await userEvent.click(screen.getByRole('button', { name: '作成' }))

      // Assert
      expect(onSubmit).toHaveBeenCalledWith(
        expect.objectContaining({ name: 'テストサークル' })
      )
    })
  })

  describe('異常系', () => {
    it('name 未入力で送信するとバリデーションエラーが表示される', async () => {
      // Arrange
      render(<CreateCircleForm onSubmit={vi.fn()} isSubmitting={false} />)

      // Act
      await userEvent.click(screen.getByRole('button', { name: '作成' }))

      // Assert
      expect(screen.getByText('サークル名は必須です')).toBeInTheDocument()
    })
  })
})

