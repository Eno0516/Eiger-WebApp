import { describe, expect, it } from 'vitest'

import { formatMonth, monthWeeks } from './month'

describe('formatMonth', () => {
  it('formatMonth は、月の見出しを「2026年12月」の形で返す', () => {
    expect(formatMonth(new Date(2026, 11, 16))).toBe('2026年12月')
  })
})

describe('monthWeeks', () => {
  it('その月の 1 日を含む週の月曜から、末日を含む週の日曜までを、週ごとに区切って返す', () => {
    // 2026-12-01 は火曜、2026-12-31 は木曜
    const weeks = monthWeeks(new Date(2026, 11, 16, 15, 30))

    expect(weeks).toHaveLength(5)
    expect(weeks.every((w) => w.length === 7)).toBe(true)
    expect(weeks[0][0]).toEqual(new Date(2026, 10, 30)) // 前の月の月曜 0:00
    expect(weeks[4][6]).toEqual(new Date(2027, 0, 3)) // 次の月の日曜 0:00
  })

  it('1 日が月曜の月は、1 日から始まる', () => {
    // 2027-02-01 は月曜、2027-02-28 は日曜
    const weeks = monthWeeks(new Date(2027, 1, 10))

    expect(weeks).toHaveLength(4)
    expect(weeks[0][0]).toEqual(new Date(2027, 1, 1))
    expect(weeks[3][6]).toEqual(new Date(2027, 1, 28))
  })

  it('6 週にまたがる月は、6 行になる', () => {
    // 2026-08-01 は土曜、2026-08-31 は月曜
    const weeks = monthWeeks(new Date(2026, 7, 1))

    expect(weeks).toHaveLength(6)
    expect(weeks[5][0]).toEqual(new Date(2026, 7, 31))
  })
})
