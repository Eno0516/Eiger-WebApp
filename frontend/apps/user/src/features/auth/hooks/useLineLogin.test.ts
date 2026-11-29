import { renderHook, act } from '@testing-library/react'
import { describe, it, expect, vi, beforeEach } from 'vitest'
import { useLineLogin } from './useLineLogin'

const { mockLineAuth, mockLogin, mockLiffInit, mockLiffIsLoggedIn, mockLiffLogin, mockLiffGetIDToken } = vi.hoisted(() => ({
  mockLineAuth: vi.fn(),
  mockLogin: vi.fn(),
  mockLiffInit: vi.fn(),
  mockLiffIsLoggedIn: vi.fn(),
  mockLiffLogin: vi.fn(),
  mockLiffGetIDToken: vi.fn(),
}))

vi.mock('@line/liff', () => ({
  default: {
    init: mockLiffInit,
    isLoggedIn: mockLiffIsLoggedIn,
    login: mockLiffLogin,
    getIDToken: mockLiffGetIDToken,
  },
}))

vi.mock('@eiger/gen', () => ({
  lineAuth: mockLineAuth,
}))

vi.mock('@eiger/shared/hooks', () => ({
  useAuth: () => ({ login: mockLogin }),
}))

describe('useLineLogin', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    mockLiffInit.mockResolvedValue(undefined)
    mockLiffIsLoggedIn.mockReturnValue(true)
    mockLiffGetIDToken.mockReturnValue('id-token')
  })

  describe('正常系', () => {
    it('ログイン済みなら lineAuth に ID トークンを渡す', async () => {
      // Arrange
      mockLineAuth.mockResolvedValue({ token: 'jwt-token', is_new_user: false })
      const { result } = renderHook(() => useLineLogin())

      // Act
      await act(async () => {
        await result.current.loginWithLine()
      })

      // Assert
      expect(mockLineAuth).toHaveBeenCalledWith({ id_token: 'id-token' })
    })

    it('認証に成功すると返ったトークンで login する', async () => {
      // Arrange
      mockLineAuth.mockResolvedValue({ token: 'jwt-token', is_new_user: false })
      const { result } = renderHook(() => useLineLogin())

      // Act
      await act(async () => {
        await result.current.loginWithLine()
      })

      // Assert
      expect(mockLogin).toHaveBeenCalledWith('jwt-token')
    })

    it('新規ユーザーなら { isNewUser: true } を返す', async () => {
      // Arrange
      mockLineAuth.mockResolvedValue({ token: 'jwt-token', is_new_user: true })
      const { result } = renderHook(() => useLineLogin())

      // Act
      let out: Awaited<ReturnType<typeof result.current.loginWithLine>>
      await act(async () => {
        out = await result.current.loginWithLine()
      })

      // Assert
      expect(out!).toEqual({ isNewUser: true })
    })

    it('既存ユーザーなら { isNewUser: false } を返す', async () => {
      // Arrange
      mockLineAuth.mockResolvedValue({ token: 'jwt-token', is_new_user: false })
      const { result } = renderHook(() => useLineLogin())

      // Act
      let out: Awaited<ReturnType<typeof result.current.loginWithLine>>
      await act(async () => {
        out = await result.current.loginWithLine()
      })

      // Assert
      expect(out!).toEqual({ isNewUser: false })
    })

    it('LINE 未ログインなら liff.login を呼ぶ', async () => {
      // Arrange
      mockLiffIsLoggedIn.mockReturnValue(false)
      const { result } = renderHook(() => useLineLogin())

      // Act
      await act(async () => {
        await result.current.loginWithLine()
      })

      // Assert
      expect(mockLiffLogin).toHaveBeenCalledTimes(1)
    })

    it('LINE 未ログインなら null を返す', async () => {
      // Arrange
      mockLiffIsLoggedIn.mockReturnValue(false)
      const { result } = renderHook(() => useLineLogin())

      // Act
      let out: Awaited<ReturnType<typeof result.current.loginWithLine>>
      await act(async () => {
        out = await result.current.loginWithLine()
      })

      // Assert
      expect(out!).toBeNull()
    })

    it('LINE 未ログインなら lineAuth を呼ばない', async () => {
      // Arrange
      mockLiffIsLoggedIn.mockReturnValue(false)
      const { result } = renderHook(() => useLineLogin())

      // Act
      await act(async () => {
        await result.current.loginWithLine()
      })

      // Assert
      expect(mockLineAuth).not.toHaveBeenCalled()
    })
  })

  describe('異常系', () => {
    it('ID トークンが取得できないとき error を設定する', async () => {
      // Arrange
      mockLiffGetIDToken.mockReturnValue(null)
      const { result } = renderHook(() => useLineLogin())

      // Act
      await act(async () => {
        await result.current.loginWithLine()
      })

      // Assert
      expect(result.current.error).toBe('LINE ログインに失敗しました。もう一度お試しください。')
    })

    it('ID トークンが取得できないとき null を返す', async () => {
      // Arrange
      mockLiffGetIDToken.mockReturnValue(null)
      const { result } = renderHook(() => useLineLogin())

      // Act
      let out: Awaited<ReturnType<typeof result.current.loginWithLine>>
      await act(async () => {
        out = await result.current.loginWithLine()
      })

      // Assert
      expect(out!).toBeNull()
    })

    it('lineAuth が失敗したとき error を設定する', async () => {
      // Arrange
      mockLineAuth.mockRejectedValue(new Error('network error'))
      const { result } = renderHook(() => useLineLogin())

      // Act
      await act(async () => {
        await result.current.loginWithLine()
      })

      // Assert
      expect(result.current.error).toBe('LINE ログインに失敗しました。もう一度お試しください。')
    })

    it('lineAuth が失敗したとき null を返す', async () => {
      // Arrange
      mockLineAuth.mockRejectedValue(new Error('network error'))
      const { result } = renderHook(() => useLineLogin())

      // Act
      let out: Awaited<ReturnType<typeof result.current.loginWithLine>>
      await act(async () => {
        out = await result.current.loginWithLine()
      })

      // Assert
      expect(out!).toBeNull()
    })
  })
})
