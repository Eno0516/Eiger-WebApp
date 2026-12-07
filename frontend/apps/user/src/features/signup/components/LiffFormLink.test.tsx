import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { render, screen, fireEvent } from '@testing-library/react'
import { LiffFormLink } from './LiffFormLink'

describe('LiffFormLink', () => {
  beforeEach(() => {
    vi.stubGlobal('open', vi.fn())
    vi.stubEnv('VITE_LIFF_SIGNUP_FORM_URL', 'https://liff.example.com')
  })

  afterEach(() => {
    vi.unstubAllEnvs()
  })

  describe('正常系', () => {
    it('ボタンをクリックすると新規タブで LIFF フォームが開く', () => {
      // Arrange
      render(<LiffFormLink />)

      // Act
      fireEvent.click(screen.getByRole('button', { name: '登録フォームを開く' }))

      // Assert
      expect(window.open).toHaveBeenCalledWith(
        expect.any(String),
        '_blank',
        'noopener,noreferrer',
      )
    })

    it('onOpen コールバックがクリック時に呼ばれる', () => {
      // Arrange
      const onOpen = vi.fn()
      render(<LiffFormLink onOpen={onOpen} />)

      // Act
      fireEvent.click(screen.getByRole('button', { name: '登録フォームを開く' }))

      // Assert
      expect(onOpen).toHaveBeenCalledOnce()
    })
  })

  describe('異常系', () => {
    it('VITE_LIFF_SIGNUP_FORM_URL が未設定のときボタンが disabled になる', () => {
      // Arrange
      vi.stubEnv('VITE_LIFF_SIGNUP_FORM_URL', '')
      render(<LiffFormLink />)

      // Assert
      expect(screen.getByRole('button', { name: '登録フォームを開く' })).toBeDisabled()
    })
  })
})
