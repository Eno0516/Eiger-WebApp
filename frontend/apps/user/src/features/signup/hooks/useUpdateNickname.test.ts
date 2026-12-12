import { renderHook } from '@testing-library/react'
import { describe, it, expect, vi, beforeEach } from 'vitest'
import { useUpdateNickname } from './useUpdateNickname'

const { mockMutate, mockNotifyError } = vi.hoisted(() => ({
  mockMutate: vi.fn(),
  mockNotifyError: vi.fn(),
}))

let mockUser: { userId: string; isSystemAdmin: boolean } | null = { userId: 'user-1', isSystemAdmin: false }
let mockIsPending = false

vi.mock('@eiger/gen', () => ({
  useUpdateDisplayName: () => ({
    mutate: mockMutate,
    isPending: mockIsPending,
  }),
}))

vi.mock('@eiger/shared/hooks', () => ({
  useAuth: () => ({ user: mockUser }),
}))

vi.mock('@eiger/shared/errors', async (importOriginal) => {
  const actual = await importOriginal<typeof import('@eiger/shared/errors')>()
  return {
    ...actual,
    useErrorNotification: () => ({ notifyError: mockNotifyError }),
  }
})

describe('useUpdateNickname', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    mockUser = { userId: 'user-1', isSystemAdmin: false }
    mockIsPending = false
  })

  describe('正常系', () => {
    it('submit でログイン中ユーザーの display_name を更新する', () => {
      // Arrange
      const { result } = renderHook(() => useUpdateNickname())

      // Act
      result.current.submit('てすと')

      // Assert
      expect(mockMutate).toHaveBeenCalledWith(
        { id: 'user-1', data: { display_name: 'てすと' } },
        expect.objectContaining({ onSuccess: expect.any(Function), onError: expect.any(Function) }),
      )
    })

    it('更新成功時に onSuccess へ userId を渡す', () => {
      // Arrange
      mockMutate.mockImplementation((_vars, options) => {
        options?.onSuccess?.()
      })
      const onSuccess = vi.fn()
      const { result } = renderHook(() => useUpdateNickname())

      // Act
      result.current.submit('てすと', { onSuccess })

      // Assert
      expect(onSuccess).toHaveBeenCalledWith('user-1')
    })

    it('送信中は isSubmitting が true になる', () => {
      // Arrange
      mockIsPending = true

      // Act
      const { result } = renderHook(() => useUpdateNickname())

      // Assert
      expect(result.current.isSubmitting).toBe(true)
    })
  })

  describe('異常系', () => {
    it('ニックネームが空白のみのとき mutate を呼ばない', () => {
      // Arrange
      const { result } = renderHook(() => useUpdateNickname())

      // Act
      result.current.submit('   ')

      // Assert
      expect(mockMutate).not.toHaveBeenCalled()
    })

    it('ひらがな 6 文字以内でないとき mutate を呼ばない', () => {
      const { result } = renderHook(() => useUpdateNickname())

      result.current.submit('山田')
      result.current.submit('ななもじもじもじ')

      expect(mockMutate).not.toHaveBeenCalled()
    })

    it('未ログインのとき mutate を呼ばない', () => {
      // Arrange
      mockUser = null
      const { result } = renderHook(() => useUpdateNickname())

      // Act
      result.current.submit('てすと')

      // Assert
      expect(mockMutate).not.toHaveBeenCalled()
    })

    it('更新失敗時に notifyError が呼ばれる', () => {
      // Arrange
      const err = new Error('failed')
      mockMutate.mockImplementation((_vars, options) => {
        options?.onError?.(err)
      })
      const { result } = renderHook(() => useUpdateNickname())

      // Act
      result.current.submit('てすと')

      // Assert
      expect(mockNotifyError).toHaveBeenCalledWith(err)
    })
  })
})
