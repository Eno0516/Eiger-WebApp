import { render, screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { LineLoginButton } from './LineLoginButton'

// @line/liff をモック
vi.mock('@line/liff', () => ({
  default: {
    init: vi.fn(),
    isLoggedIn: vi.fn(),
    login: vi.fn(),
    logout: vi.fn(),
    getIDToken: vi.fn(),
    getDecodedIDToken: vi.fn(),
  },
}))

// react-router-dom の useNavigate をモック
const mockNavigate = vi.fn()
vi.mock('react-router-dom', () => ({
  useNavigate: () => mockNavigate,
}))

// lineAuth をモック
vi.mock('@eiger/gen', () => ({
  lineAuth: vi.fn(),
}))

// useAuth をモック
const mockLogin = vi.fn()
vi.mock('@eiger/shared/hooks', () => ({
  useAuth: () => ({
    login: mockLogin,
  }),
}))

import liff from '@line/liff'
import { lineAuth } from '@eiger/gen'

const mockLiffInit = () => (liff.init as ReturnType<typeof vi.fn>)
const mockLiffIsLoggedIn = () => (liff.isLoggedIn as ReturnType<typeof vi.fn>)
const mockLiffGetIDToken = () => (liff.getIDToken as ReturnType<typeof vi.fn>)
const mockLineAuth = lineAuth as ReturnType<typeof vi.fn>

describe('LineLoginButton', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    mockLiffInit().mockResolvedValue(undefined)
    mockLiffIsLoggedIn().mockReturnValue(true)
    ;(liff.getDecodedIDToken as ReturnType<typeof vi.fn>).mockReturnValue({ exp: Math.floor(Date.now() / 1000) + 3600 })
  })

  describe('正常系', () => {
    it('LIFF が未ログインのとき liff.login() を呼び出す', async () => {
      // Arrange
      mockLiffIsLoggedIn().mockReturnValue(false)
      render(<LineLoginButton />)

      // Act
      await userEvent.click(screen.getByTestId('line-login-button'))

      // Assert
      expect(liff.login).toHaveBeenCalled()
    })

    it('ログインに成功すると返ったトークンで login する', async () => {
      // Arrange
      mockLiffGetIDToken().mockReturnValue('mock-id-token')
      mockLineAuth.mockResolvedValue({ token: 'jwt', is_new_user: true })
      render(<LineLoginButton />)

      // Act
      await userEvent.click(screen.getByTestId('line-login-button'))

      // Assert
      expect(mockLogin).toHaveBeenCalledWith('jwt')
    })

    it('is_new_user が true のとき /sign_up にリダイレクトする', async () => {
      // Arrange
      mockLiffGetIDToken().mockReturnValue('mock-id-token')
      mockLineAuth.mockResolvedValue({ token: 'jwt', is_new_user: true })
      render(<LineLoginButton />)

      // Act
      await userEvent.click(screen.getByTestId('line-login-button'))

      // Assert
      expect(mockNavigate).toHaveBeenCalledWith('/sign_up')
    })

    it('is_new_user が false のとき / にリダイレクトする', async () => {
      // Arrange
      mockLiffGetIDToken().mockReturnValue('mock-id-token')
      mockLineAuth.mockResolvedValue({ token: 'jwt', is_new_user: false })
      render(<LineLoginButton />)

      // Act
      await userEvent.click(screen.getByTestId('line-login-button'))

      // Assert
      expect(mockNavigate).toHaveBeenCalledWith('/')
    })
  })

  describe('LINE ログイン画面から戻ってきたとき', () => {
    afterEach(() => {
      window.history.replaceState(null, '', '/')
    })

    it('URL に認可コード（code）があるとボタンを押さなくても自動でログインを完了する', async () => {
      // Arrange
      window.history.replaceState(null, '', '/login?code=abc&state=xyz')
      mockLiffGetIDToken().mockReturnValue('mock-id-token')
      mockLineAuth.mockResolvedValue({ token: 'jwt', is_new_user: false })

      // Act
      render(<LineLoginButton />)

      // Assert
      await waitFor(() => expect(mockLogin).toHaveBeenCalledWith('jwt'))
      expect(mockNavigate).toHaveBeenCalledWith('/')
    })

    it('URL に認可コードがないときは自動ではログインを始めない', () => {
      // Arrange
      window.history.replaceState(null, '', '/login')

      // Act
      render(<LineLoginButton />)

      // Assert
      expect(liff.init).not.toHaveBeenCalled()
    })
  })

  describe('異常系', () => {
    it('IDトークンが取得できないときエラーメッセージを表示する', async () => {
      // Arrange
      mockLiffGetIDToken().mockReturnValue(null)
      render(<LineLoginButton />)

      // Act
      await userEvent.click(screen.getByTestId('line-login-button'))

      // Assert
      expect(screen.getByRole('alert')).toBeInTheDocument()
    })

    it('エラー発生時にエラーメッセージを表示する', async () => {
      // Arrange
      mockLiffGetIDToken().mockReturnValue('mock-id-token')
      mockLineAuth.mockRejectedValue(new Error('network error'))
      render(<LineLoginButton />)

      // Act
      await userEvent.click(screen.getByTestId('line-login-button'))

      // Assert
      expect(screen.getByRole('alert')).toBeInTheDocument()
    })
  })
})
