import { act, renderHook } from '@testing-library/react'
import { describe, it, expect, vi, beforeEach } from 'vitest'
import { useCircleMemberships } from './useCircleMemberships'

const { mockUseListMyCircles, mockMutate, mockInvalidate } = vi.hoisted(() => ({
  mockUseListMyCircles: vi.fn(),
  mockMutate: vi.fn(),
  mockInvalidate: vi.fn(),
}))

vi.mock('@eiger/gen', () => ({
  useListMyCircles: () => mockUseListMyCircles(),
  useApplyCircle: () => ({ mutate: mockMutate, isPending: false }),
  getListMyCirclesQueryKey: () => ['/me/circles'],
}))

vi.mock('@tanstack/react-query', () => ({
  useQueryClient: () => ({ invalidateQueries: mockInvalidate }),
}))

const mine = (circle_id: string, role: string) => ({ circle_id, role })

describe('useCircleMemberships', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    mockUseListMyCircles.mockReturnValue({ data: [], isLoading: false })
  })

  describe('正常系', () => {
    it('関わりのないサークルは none になる', () => {
      const { result } = renderHook(() => useCircleMemberships())
      expect(result.current.statusOf('c1')).toBe('none')
    })

    it('参加申請中（visitor）のサークルは pending になる', () => {
      mockUseListMyCircles.mockReturnValue({ data: [mine('c1', 'visitor')], isLoading: false })
      const { result } = renderHook(() => useCircleMemberships())
      expect(result.current.statusOf('c1')).toBe('pending')
    })

    it('参加済み（member）のサークルは member になる', () => {
      mockUseListMyCircles.mockReturnValue({ data: [mine('c1', 'member')], isLoading: false })
      const { result } = renderHook(() => useCircleMemberships())
      expect(result.current.statusOf('c1')).toBe('member')
    })

    it('管理者（admin）のサークルも、入れるので member になる', () => {
      mockUseListMyCircles.mockReturnValue({ data: [mine('c1', 'admin')], isLoading: false })
      const { result } = renderHook(() => useCircleMemberships())
      expect(result.current.statusOf('c1')).toBe('member')
    })

    it('管理者（admin）のサークルだけ、isAdminOf が true になる', () => {
      mockUseListMyCircles.mockReturnValue({ data: [mine('c1', 'admin'), mine('c2', 'member'), mine('c3', 'visitor')], isLoading: false })
      const { result } = renderHook(() => useCircleMemberships())
      expect(result.current.isAdminOf('c1')).toBe(true)
      expect(result.current.isAdminOf('c2')).toBe(false)
      expect(result.current.isAdminOf('c3')).toBe(false)
      expect(result.current.isAdminOf('none')).toBe(false)
    })

    it('読み込み中であることを返す', () => {
      mockUseListMyCircles.mockReturnValue({ data: undefined, isLoading: true })
      const { result } = renderHook(() => useCircleMemberships())
      expect(result.current.isLoading).toBe(true)
    })

    it('apply するとそのサークルの参加申請 API を呼ぶ', () => {
      const { result } = renderHook(() => useCircleMemberships())
      act(() => result.current.apply('c1'))
      expect(mockMutate).toHaveBeenCalledWith({ id: 'c1' }, expect.any(Object))
    })

    it('参加申請が成功すると、参加状況を取り直す', () => {
      mockMutate.mockImplementation((_vars, options) => options.onSuccess())
      const { result } = renderHook(() => useCircleMemberships())
      act(() => result.current.apply('c1'))
      expect(mockInvalidate).toHaveBeenCalledWith({ queryKey: ['/me/circles'] })
    })
  })

  describe('異常系', () => {
    it('参加申請が失敗したら、参加状況は取り直さない', () => {
      mockMutate.mockImplementation((_vars, options) => options.onError?.(new Error('x')))
      const { result } = renderHook(() => useCircleMemberships())
      act(() => result.current.apply('c1'))
      expect(mockInvalidate).not.toHaveBeenCalled()
    })

    it('想定外の立場の値は none として扱う', () => {
      mockUseListMyCircles.mockReturnValue({ data: [mine('c1', 'owner')], isLoading: false })
      const { result } = renderHook(() => useCircleMemberships())
      expect(result.current.statusOf('c1')).toBe('none')
    })

    it('取得に失敗して data が無いときも、none として扱い落ちない', () => {
      mockUseListMyCircles.mockReturnValue({ data: undefined, isLoading: false })
      const { result } = renderHook(() => useCircleMemberships())
      expect(result.current.statusOf('c1')).toBe('none')
    })
  })
})
