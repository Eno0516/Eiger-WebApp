import { act, renderHook } from '@testing-library/react'
import { describe, expect, it } from 'vitest'

import { useMonth } from './useMonth'

const dec16 = () => new Date(2026, 11, 16, 8, 0)

describe('useMonth', () => {
  it('useMonth は、今日を含む月の 1 日と、カレンダーに並べる週を返す', () => {
    const { result } = renderHook(() => useMonth(dec16))

    expect(result.current.month).toEqual(new Date(2026, 11, 1))
    expect(result.current.weeks).toHaveLength(5)
    expect(result.current.weeks[0][0]).toEqual(new Date(2026, 10, 30))
  })

  it('useMonth は、カレンダーに並ぶ日を 1 列にした days を返す', () => {
    const { result } = renderHook(() => useMonth(dec16))

    expect(result.current.days).toHaveLength(35)
    expect(result.current.days[0]).toEqual(new Date(2026, 10, 30))
    expect(result.current.days[34]).toEqual(new Date(2027, 0, 3))
  })

  it('prevMonth は、前の月にする', () => {
    const { result } = renderHook(() => useMonth(dec16))

    act(() => result.current.prevMonth())

    expect(result.current.month).toEqual(new Date(2026, 10, 1))
  })

  it('nextMonth は、次の月にする', () => {
    const { result } = renderHook(() => useMonth(dec16))

    act(() => result.current.nextMonth())

    expect(result.current.month).toEqual(new Date(2027, 0, 1))
  })

  it('nextMonth は、31 日から動かしても月を飛ばさない', () => {
    const { result } = renderHook(() => useMonth(() => new Date(2027, 0, 31)))

    act(() => result.current.nextMonth())

    expect(result.current.month).toEqual(new Date(2027, 1, 1))
  })

  it('useMonth は、再描画しても同じ月の days を同じ参照で返す', () => {
    const { result, rerender } = renderHook(() => useMonth(dec16))
    const before = result.current.days

    rerender()

    expect(result.current.days).toBe(before)
  })
})
