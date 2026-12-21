import { renderHook, act } from '@testing-library/react'
import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { useLineLogin } from './useLineLogin'

const { mockLineAuth, mockLogin, mockLiffInit, mockLiffIsLoggedIn, mockLiffLogin, mockLiffLogout, mockLiffGetIDToken, mockLiffGetDecodedIDToken } = vi.hoisted(() => ({
  mockLineAuth: vi.fn(),
  mockLogin: vi.fn(),
  mockLiffInit: vi.fn(),
  mockLiffIsLoggedIn: vi.fn(),
  mockLiffLogin: vi.fn(),
  mockLiffLogout: vi.fn(),
  mockLiffGetIDToken: vi.fn(),
  mockLiffGetDecodedIDToken: vi.fn(),
}))

vi.mock('@line/liff', () => ({
  default: {
    init: mockLiffInit,
    isLoggedIn: mockLiffIsLoggedIn,
    login: mockLiffLogin,
    logout: mockLiffLogout,
    getIDToken: mockLiffGetIDToken,
    getDecodedIDToken: mockLiffGetDecodedIDToken,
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
    // 既定では、有効期限が 1 時間先の ID トークン
    mockLiffGetDecodedIDToken.mockReturnValue({ exp: Math.floor(Date.now() / 1000) + 3600 })
  })

  describe('開発用の LINE 認証モック', () => {
    afterEach(() => {
      vi.unstubAllEnvs()
    })

    it('モック有効なら LIFF を使わず、dev: のトークンでサーバー認証する', async () => {
      // Arrange
      vi.stubEnv('VITE_DEV_LINE_MOCK', 'true')
      mockLineAuth.mockResolvedValue({ token: 'jwt-token', is_new_user: false })
      const { result } = renderHook(() => useLineLogin())

      // Act
      await act(async () => {
        await result.current.loginWithLine()
      })

      // Assert
      expect(mockLiffInit).not.toHaveBeenCalled()
      expect(mockLineAuth).toHaveBeenCalledWith({ id_token: 'dev:user' })
      expect(mockLogin).toHaveBeenCalledWith('jwt-token')
    })

    it('モック有効でも、本番ビルドでは使わず LIFF でログインする', async () => {
      // Arrange
      vi.stubEnv('VITE_DEV_LINE_MOCK', 'true')
      vi.stubEnv('DEV', false)
      mockLineAuth.mockResolvedValue({ token: 'jwt-token', is_new_user: false })
      const { result } = renderHook(() => useLineLogin())

      // Act
      await act(async () => {
        await result.current.loginWithLine()
      })

      // Assert
      expect(mockLiffInit).toHaveBeenCalled()
      expect(mockLineAuth).toHaveBeenCalledWith({ id_token: 'id-token' })
    })
  })

  describe('ID トークンの有効期限', () => {
    it('期限切れの ID トークンは送らず、LINE にログインし直す', async () => {
      // Arrange: LIFF が覚えているトークンが、1 分前に期限切れになっている
      mockLiffGetDecodedIDToken.mockReturnValue({ exp: Math.floor(Date.now() / 1000) - 60 })
      const { result } = renderHook(() => useLineLogin())

      // Act
      let loginResult: unknown
      await act(async () => {
        loginResult = await result.current.loginWithLine()
      })

      // Assert
      expect(mockLineAuth).not.toHaveBeenCalled()
      expect(mockLiffLogout).toHaveBeenCalled()
      expect(mockLiffLogin).toHaveBeenCalled()
      expect(loginResult).toBeNull()
    })

    it('期限内の ID トークンなら、そのまま送る', async () => {
      // Arrange
      mockLineAuth.mockResolvedValue({ token: 'jwt-token', is_new_user: false })
      const { result } = renderHook(() => useLineLogin())

      // Act
      await act(async () => {
        await result.current.loginWithLine()
      })

      // Assert
      expect(mockLiffLogout).not.toHaveBeenCalled()
      expect(mockLineAuth).toHaveBeenCalledWith({ id_token: 'id-token' })
    })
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
