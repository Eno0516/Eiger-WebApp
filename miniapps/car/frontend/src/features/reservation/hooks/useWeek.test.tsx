import { act, renderHook } from '@testing-library/react'
import { describe, expect, it } from 'vitest'

import { useWeek } from './useWeek'

const wednesday = () => new Date(2026, 11, 16, 8, 0)

describe('useWeek', () => {
  it('useWeek は、今日を含む月曜始まりの 7 日を返す', () => {
    const { result } = renderHook(() => useWeek(wednesday))

    expect(result.current.days).toHaveLength(7)
    expect(result.current.days[0]).toEqual(new Date(2026, 11, 14))
    expect(result.current.days[6]).toEqual(new Date(2026, 11, 20))
  })

  it('prevWeek は、1 週間前の週にする', () => {
    const { result } = renderHook(() => useWeek(wednesday))

    act(() => result.current.prevWeek())

    expect(result.current.days[0]).toEqual(new Date(2026, 11, 7))
  })

  it('nextWeek は、1 週間後の週にする', () => {
    const { result } = renderHook(() => useWeek(wednesday))

    act(() => result.current.nextWeek())

    expect(result.current.days[0]).toEqual(new Date(2026, 11, 21))
  })

  it('nextWeek は、再描画しても同じ週の days を同じ参照で返す', () => {
    const { result, rerender } = renderHook(() => useWeek(wednesday))
    const before = result.current.days

    rerender()

    expect(result.current.days).toBe(before)
  })
})
