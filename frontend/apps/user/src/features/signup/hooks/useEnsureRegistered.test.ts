import { renderHook } from '@testing-library/react'
import { describe, it, expect, vi, beforeEach } from 'vitest'
import { useEnsureRegistered } from './useEnsureRegistered'

const { mockGetUserById } = vi.hoisted(() => ({ mockGetUserById: vi.fn() }))

vi.mock('@eiger/gen', () => ({ getUserById: mockGetUserById }))
vi.mock('@eiger/shared/hooks', () => ({
  useAuth: () => ({ user: { userId: 'user-1', isSystemAdmin: false } }),
}))

describe('useEnsureRegistered', () => {
  beforeEach(() => {
    vi.clearAllMocks()
  })

  it('初期登録済みなら true を返す', async () => {
    mockGetUserById.mockResolvedValue({ id: 'user-1', is_registered: true })
    const { result } = renderHook(() => useEnsureRegistered())
    expect(await result.current()).toBe(true)
    expect(mockGetUserById).toHaveBeenCalledWith('user-1')
  })

  it('初期登録がまだなら false を返す', async () => {
    mockGetUserById.mockResolvedValue({ id: 'user-1', is_registered: false })
    const { result } = renderHook(() => useEnsureRegistered())
    expect(await result.current()).toBe(false)
  })

  it('確認に失敗したときは true を返す（サーバー側の判定に任せる）', async () => {
    mockGetUserById.mockRejectedValue(new Error('network'))
    const { result } = renderHook(() => useEnsureRegistered())
    expect(await result.current()).toBe(true)
  })
})
