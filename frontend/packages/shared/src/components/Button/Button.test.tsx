import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, it, expect, vi } from 'vitest'
import { Button } from './Button'

describe('Button', () => {
  describe('正常系', () => {
    it('children をレンダリングする', () => {
      // Arrange
      // Act
      render(<Button>送信</Button>)
      // Assert
      expect(screen.getByRole('button', { name: '送信' })).toBeInTheDocument()
    })

    it('loading=true のとき "Loading..." と表示される', () => {
      // Arrange
      // Act
      render(<Button loading>送信</Button>)
      // Assert
      expect(screen.getByText('Loading...')).toBeInTheDocument()
    })

    it('loading=true のときボタンが disabled になる', () => {
      // Arrange
      // Act
      render(<Button loading>送信</Button>)
      // Assert
      expect(screen.getByRole('button')).toBeDisabled()
    })

    it('クリックで onClick ハンドラが呼ばれる', async () => {
      // Arrange
      const handleClick = vi.fn()
      render(<Button onClick={handleClick}>送信</Button>)
      // Act
      await userEvent.click(screen.getByRole('button'))
      // Assert
      expect(handleClick).toHaveBeenCalledTimes(1)
    })
  })

  describe('異常系', () => {
    it('disabled=true のとき ボタンが disabled になる', () => {
      // Arrange
      // Act
      render(<Button disabled>送信</Button>)
      // Assert
      expect(screen.getByRole('button')).toBeDisabled()
    })

    it('disabled のとき クリックしても onClick が呼ばれない', async () => {
      // Arrange
      const handleClick = vi.fn()
      render(<Button disabled onClick={handleClick}>送信</Button>)
      // Act
      await userEvent.click(screen.getByRole('button'))
      // Assert
      expect(handleClick).not.toHaveBeenCalled()
    })

    it('loading のとき クリックしても onClick が呼ばれない', async () => {
      // Arrange
      const handleClick = vi.fn()
      render(<Button loading onClick={handleClick}>送信</Button>)
      // Act
      await userEvent.click(screen.getByRole('button'))
      // Assert
      expect(handleClick).not.toHaveBeenCalled()
    })
  })
})
