import { renderHook } from '@testing-library/react'
import { describe, it, expect, vi, beforeEach } from 'vitest'
import { useRegistrationStatus } from './useRegistrationStatus'

const { mockUseGetUserById } = vi.hoisted(() => ({ mockUseGetUserById: vi.fn() }))

vi.mock('@eiger/gen', () => ({
  useGetUserById: mockUseGetUserById,
  getGetUserByIdQueryKey: (id: string) => ['/users', id],
}))

let mockUser: { userId: string; isSystemAdmin: boolean } | null = { userId: 'user-1', isSystemAdmin: false }
vi.mock('@eiger/shared/hooks', () => ({
  useAuth: () => ({ user: mockUser }),
}))

describe('useRegistrationStatus', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    mockUser = { userId: 'user-1', isSystemAdmin: false }
  })

  it('取得中は loading', () => {
    mockUseGetUserById.mockReturnValue({ data: undefined, isPending: true, isError: false })

    const { result } = renderHook(() => useRegistrationStatus())

    expect(result.current).toBe('loading')
  })

  it('is_registered が true なら registered', () => {
    mockUseGetUserById.mockReturnValue({ data: { is_registered: true }, isPending: false, isError: false })

    const { result } = renderHook(() => useRegistrationStatus())

    expect(result.current).toBe('registered')
  })

  it('is_registered が false（未登録・必須項目の欠落）なら unregistered', () => {
    mockUseGetUserById.mockReturnValue({ data: { is_registered: false }, isPending: false, isError: false })

    const { result } = renderHook(() => useRegistrationStatus())

    expect(result.current).toBe('unregistered')
  })

  it('取得に失敗したら unknown（登録の強制はバックエンドが行う）', () => {
    mockUseGetUserById.mockReturnValue({ data: undefined, isPending: false, isError: true })

    const { result } = renderHook(() => useRegistrationStatus())

    expect(result.current).toBe('unknown')
  })

  it('ログイン中ユーザーの ID で取得する。未ログインなら取得しない', () => {
    mockUseGetUserById.mockReturnValue({ data: undefined, isPending: true, isError: false })
    renderHook(() => useRegistrationStatus())
    expect(mockUseGetUserById).toHaveBeenCalledWith('user-1', { query: { enabled: true, queryKey: ['/users', 'user-1'] } })

    mockUser = null
    renderHook(() => useRegistrationStatus())
    expect(mockUseGetUserById).toHaveBeenLastCalledWith('', { query: { enabled: false, queryKey: ['/users', ''] } })
  })
})
