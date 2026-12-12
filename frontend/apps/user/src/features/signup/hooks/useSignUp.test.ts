import { renderHook, act } from '@testing-library/react'
import { describe, it, expect, vi, beforeEach } from 'vitest'
import { useSignUp } from './useSignUp'

const { mockMutateAsync, mockNotifyError, mockInvalidateQueries } = vi.hoisted(() => ({
  mockMutateAsync: vi.fn(),
  mockNotifyError: vi.fn(),
  mockInvalidateQueries: vi.fn(),
}))

vi.mock('@eiger/gen', () => ({
  useSignup: () => ({ mutateAsync: mockMutateAsync }),
  getGetUserByIdQueryKey: (id: string) => ['/users', id],
}))

vi.mock('@tanstack/react-query', () => ({
  useQueryClient: () => ({ invalidateQueries: mockInvalidateQueries }),
}))

vi.mock('@eiger/shared/hooks', () => ({
  useAuth: () => ({ user: { userId: 'user-1', isSystemAdmin: false } }),
}))

vi.mock('@eiger/shared/errors', async (importOriginal) => {
  const actual = await importOriginal<typeof import('@eiger/shared/errors')>()
  return { ...actual, useErrorNotification: () => ({ notifyError: mockNotifyError }) }
})

const input = { displayName: 'たろう', university: '大阪大学', faculty: '工学部', grade: 'B2' as const }

describe('useSignUp', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    mockMutateAsync.mockResolvedValue({})
    mockInvalidateQueries.mockResolvedValue(undefined)
  })

  describe('正常系', () => {
    it('あだ名・大学・学部・学年をバックエンドへ送る（個人情報は扱わない）', async () => {
      const { result } = renderHook(() => useSignUp())

      await act(() => result.current.submit(input))

      expect(mockMutateAsync).toHaveBeenCalledWith({
        data: { display_name: 'たろう', university: '大阪大学', faculty: '工学部', grade: 'B2' },
      })
    })

    it('成功したら、登録状況（GET /users/{id}）のキャッシュを無効化する（ガードが登録済みと判定できるように）', async () => {
      const { result } = renderHook(() => useSignUp())

      await act(() => result.current.submit(input))

      expect(mockInvalidateQueries).toHaveBeenCalledWith({ queryKey: ['/users', 'user-1'] })
    })

    it('成功したら true を返す', async () => {
      const { result } = renderHook(() => useSignUp())

      let ok: boolean | undefined
      await act(async () => {
        ok = await result.current.submit(input)
      })

      expect(ok).toBe(true)
    })
  })

  describe('異常系', () => {
    it('バックエンドが失敗したらエラー通知して false を返す', async () => {
      mockMutateAsync.mockRejectedValue(new Error('500'))
      const { result } = renderHook(() => useSignUp())

      let ok: boolean | undefined
      await act(async () => {
        ok = await result.current.submit(input)
      })

      expect(ok).toBe(false)
      expect(mockNotifyError).toHaveBeenCalled()
      expect(mockInvalidateQueries).not.toHaveBeenCalled()
    })
  })
})
