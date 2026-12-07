import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { renderHook } from '@testing-library/react'
import { describe, it, expect, vi, beforeEach } from 'vitest'
import type { ReactNode } from 'react'
import { useCircleMembers } from './useCircleMembers'

const {
  mockUseGetCircleMembers,
  mockUseUpdateCircleMemberRole,
  mockGetGetCircleMembersQueryKey,
  mockMutate,
} = vi.hoisted(() => ({
  mockUseGetCircleMembers: vi.fn(),
  mockUseUpdateCircleMemberRole: vi.fn(),
  mockGetGetCircleMembersQueryKey: vi.fn(),
  mockMutate: vi.fn(),
}))

type HookState = {
  members:
    | Array<{ circle_id: string; user_id: string; role: 'visitor' | 'member' | 'admin'; joined_at: string }>
    | undefined
  isLoading: boolean
}

let state: HookState
let lastUpdateOptions: { mutation?: { onSuccess?: () => void } } | undefined

vi.mock('@eiger/gen', () => ({
  useGetCircleMembers: (circleId: string) => mockUseGetCircleMembers(circleId),
  useUpdateCircleMemberRole: (options: { mutation?: { onSuccess?: () => void } }) =>
    mockUseUpdateCircleMemberRole(options),
  getGetCircleMembersQueryKey: (circleId: string) => mockGetGetCircleMembersQueryKey(circleId),
}))

function createWrapper(queryClient: QueryClient) {
  return function Wrapper({ children }: { children: ReactNode }) {
    return <QueryClientProvider client={queryClient}>{children}</QueryClientProvider>
  }
}

describe('useCircleMembers', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    state = {
      members: [
        { circle_id: 'circle-1', user_id: 'u1', role: 'member', joined_at: '2026-01-01T00:00:00Z' },
      ],
      isLoading: false,
    }

    mockUseGetCircleMembers.mockImplementation(() => ({ data: state.members, isLoading: state.isLoading }))
    mockUseUpdateCircleMemberRole.mockImplementation((options) => {
      lastUpdateOptions = options
      return { mutate: mockMutate }
    })
    mockGetGetCircleMembersQueryKey.mockImplementation((circleId: string) => ['members', circleId])
  })

  describe('正常系', () => {
    it('API のメンバーを CircleMember[] に変換して返す', () => {
      // Arrange
      const queryClient = new QueryClient()

      // Act
      const { result } = renderHook(() => useCircleMembers('circle-1'), {
        wrapper: createWrapper(queryClient),
      })

      // Assert
      expect(result.current.members).toEqual([
        { circleId: 'circle-1', userId: 'u1', role: 'member', joinedAt: '2026-01-01T00:00:00Z' },
      ])
    })

    it('changeRole で circleId・userId・role を付けて mutate する', () => {
      // Arrange
      const queryClient = new QueryClient()
      const { result } = renderHook(() => useCircleMembers('circle-1'), {
        wrapper: createWrapper(queryClient),
      })

      // Act
      result.current.changeRole('u1', 'admin')

      // Assert
      expect(mockMutate).toHaveBeenCalledWith({ id: 'circle-1', userId: 'u1', data: { role: 'admin' } })
    })

    it('ロール変更成功時にメンバー一覧のクエリを無効化する', () => {
      // Arrange
      mockMutate.mockImplementation(() => {
        lastUpdateOptions?.mutation?.onSuccess?.()
      })
      const queryClient = new QueryClient()
      const invalidateSpy = vi.spyOn(queryClient, 'invalidateQueries')
      const { result } = renderHook(() => useCircleMembers('circle-1'), {
        wrapper: createWrapper(queryClient),
      })

      // Act
      result.current.changeRole('u1', 'admin')

      // Assert
      expect(invalidateSpy).toHaveBeenCalledWith({ queryKey: ['members', 'circle-1'] })
    })
  })

  describe('異常系', () => {
    it('circleId が空のとき changeRole しても mutate は呼ばれない', () => {
      // Arrange
      const queryClient = new QueryClient()
      const { result } = renderHook(() => useCircleMembers(''), {
        wrapper: createWrapper(queryClient),
      })

      // Act
      result.current.changeRole('u1', 'admin')

      // Assert
      expect(mockMutate).not.toHaveBeenCalled()
    })
  })
})
