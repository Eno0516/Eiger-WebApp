import { renderHook, waitFor } from '@testing-library/react'
import { describe, it, expect, vi, beforeEach } from 'vitest'
import { useRegistrationWatcher } from './useRegistrationWatcher'

const { mockGetUserById } = vi.hoisted(() => ({
  mockGetUserById: vi.fn(),
}))

vi.mock('@eiger/gen', () => ({
  getUserById: mockGetUserById,
}))

vi.mock('@eiger/shared/hooks', () => ({
  useAuth: () => ({ user: { userId: 'user-1', isSystemAdmin: false } }),
}))

function deferred<T>() {
  let resolve!: (value: T | PromiseLike<T>) => void
  let reject!: (reason?: unknown) => void
  const promise = new Promise<T>((res, rej) => {
    resolve = res
    reject = rej
  })
  return { promise, resolve, reject }
}

describe('useRegistrationWatcher', () => {
  beforeEach(() => {
    vi.clearAllMocks()
  })

  describe('正常系', () => {
    it('マウント時にログイン中ユーザーの登録状況を確認する', async () => {
      // Arrange
      mockGetUserById.mockResolvedValue({ id: 'user-1', is_registered: false })

      // Act
      renderHook(() => useRegistrationWatcher({ watching: false, onRegistered: vi.fn() }))

      // Assert
      await waitFor(() => expect(mockGetUserById).toHaveBeenCalledWith('user-1'))
    })

    it('登録済みなら onRegistered を呼ぶ', async () => {
      // Arrange
      mockGetUserById.mockResolvedValue({ id: 'user-1', is_registered: true })
      const onRegistered = vi.fn()

      // Act
      renderHook(() => useRegistrationWatcher({ watching: false, onRegistered }))

      // Assert
      await waitFor(() => expect(onRegistered).toHaveBeenCalledTimes(1))
    })

    it('watching が true の間は focus のたびに登録状況を確認する', async () => {
      // Arrange（マウント時の 1 回目の確認が終わるまで待つ）
      mockGetUserById.mockResolvedValue({ id: 'user-1', is_registered: false })
      renderHook(() => useRegistrationWatcher({ watching: true, onRegistered: vi.fn() }))
      await waitFor(() => expect(mockGetUserById).toHaveBeenCalledTimes(1))

      // Act
      window.dispatchEvent(new Event('focus'))

      // Assert
      await waitFor(() => expect(mockGetUserById).toHaveBeenCalledTimes(2))
    })

    it('確認中は checking が true になる', async () => {
      // Arrange（レスポンスを保留させておく）
      const req = deferred<{ id: string; is_registered: boolean }>()
      mockGetUserById.mockReturnValue(req.promise)

      // Act
      const { result } = renderHook(() =>
        useRegistrationWatcher({ watching: false, onRegistered: vi.fn() }),
      )

      // Assert
      await waitFor(() => expect(result.current.checking).toBe(true))
    })

    it('確認が終わると checking が false に戻る', async () => {
      // Arrange（レスポンスを保留させ、確認中になるまで待つ）
      const req = deferred<{ id: string; is_registered: boolean }>()
      mockGetUserById.mockReturnValue(req.promise)
      const { result } = renderHook(() =>
        useRegistrationWatcher({ watching: false, onRegistered: vi.fn() }),
      )
      await waitFor(() => expect(result.current.checking).toBe(true))

      // Act
      req.resolve({ id: 'user-1', is_registered: false })

      // Assert
      await waitFor(() => expect(result.current.checking).toBe(false))
    })
  })

  describe('異常系', () => {
    it('未登録なら onRegistered を呼ばない', async () => {
      // Arrange
      mockGetUserById.mockResolvedValue({ id: 'user-1', is_registered: false })
      const onRegistered = vi.fn()

      // Act
      renderHook(() => useRegistrationWatcher({ watching: false, onRegistered }))

      // Assert
      await waitFor(() => expect(mockGetUserById).toHaveBeenCalledTimes(1))
      expect(onRegistered).not.toHaveBeenCalled()
    })

    it('watching が false のとき focus しても確認しない', async () => {
      // Arrange（マウント時の 1 回目の確認が終わるまで待つ）
      mockGetUserById.mockResolvedValue({ id: 'user-1', is_registered: false })
      renderHook(() => useRegistrationWatcher({ watching: false, onRegistered: vi.fn() }))
      await waitFor(() => expect(mockGetUserById).toHaveBeenCalledTimes(1))

      // Act
      window.dispatchEvent(new Event('focus'))

      // Assert
      await new Promise((resolve) => setTimeout(resolve, 0))
      expect(mockGetUserById).toHaveBeenCalledTimes(1)
    })

    it('getUserById が失敗しても例外を投げず checking が false に戻る', async () => {
      // Arrange
      mockGetUserById.mockRejectedValue(new Error('network error'))

      // Act
      const { result } = renderHook(() =>
        useRegistrationWatcher({ watching: false, onRegistered: vi.fn() }),
      )

      // Assert
      await waitFor(() => expect(mockGetUserById).toHaveBeenCalledTimes(1))
      await waitFor(() => expect(result.current.checking).toBe(false))
    })
  })
})
