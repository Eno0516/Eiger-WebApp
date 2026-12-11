import { act, renderHook } from '@testing-library/react'
import { describe, it, expect, vi, beforeEach } from 'vitest'
import { useCircleMemberships } from './useCircleMemberships'

const { mockMutate } = vi.hoisted(() => ({ mockMutate: vi.fn() }))

vi.mock('@eiger/gen', () => ({
  useApplyCircle: () => ({ mutate: mockMutate, isPending: false }),
}))

const STORAGE_KEY = 'eiger.circleMemberships'

describe('useCircleMemberships', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    window.localStorage.clear()
  })

  describe('正常系', () => {
    it('申請していないサークルは none になる', () => {
      const { result } = renderHook(() => useCircleMemberships())
      expect(result.current.statusOf('c1')).toBe('none')
    })

    it('保存されている参加済みのサークルは member になる', () => {
      window.localStorage.setItem(STORAGE_KEY, JSON.stringify({ c1: 'member' }))
      const { result } = renderHook(() => useCircleMemberships())
      expect(result.current.statusOf('c1')).toBe('member')
    })

    it('apply するとそのサークルの参加申請 API を呼ぶ', () => {
      const { result } = renderHook(() => useCircleMemberships())
      act(() => result.current.apply('c1'))
      expect(mockMutate).toHaveBeenCalledWith({ id: 'c1' }, expect.any(Object))
    })

    it('参加申請が成功すると pending になり、再読み込みしても保たれる', () => {
      mockMutate.mockImplementation((_vars, options) => options.onSuccess())
      const { result } = renderHook(() => useCircleMemberships())
      act(() => result.current.apply('c1'))
      expect(result.current.statusOf('c1')).toBe('pending')

      const { result: reloaded } = renderHook(() => useCircleMemberships())
      expect(reloaded.current.statusOf('c1')).toBe('pending')
    })
  })

  describe('異常系', () => {
    it('参加申請が失敗したら none のまま', () => {
      mockMutate.mockImplementation((_vars, options) => options.onError?.(new Error('x')))
      const { result } = renderHook(() => useCircleMemberships())
      act(() => result.current.apply('c1'))
      expect(result.current.statusOf('c1')).toBe('none')
    })

    it('保存値が壊れていても none として扱い、落ちない', () => {
      window.localStorage.setItem(STORAGE_KEY, '{broken')
      const { result } = renderHook(() => useCircleMemberships())
      expect(result.current.statusOf('c1')).toBe('none')
    })

    it('想定外の状態値は none として扱う', () => {
      window.localStorage.setItem(STORAGE_KEY, JSON.stringify({ c1: 'owner' }))
      const { result } = renderHook(() => useCircleMemberships())
      expect(result.current.statusOf('c1')).toBe('none')
    })
  })
})
