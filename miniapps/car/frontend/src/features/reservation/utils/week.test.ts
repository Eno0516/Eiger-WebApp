import { describe, expect, it } from 'vitest'

import type { Reservation } from '../types'
import { formatWeekRange, reservationsOnDay, weekDays, weekRange } from './week'

const reservation = (over: Partial<Reservation>): Reservation => ({
  id: 'r1',
  carId: 'c1',
  circleId: 'k1',
  memberId: 'm1',
  start: new Date(2026, 11, 14, 10, 0).toISOString(),
  end: new Date(2026, 11, 14, 12, 0).toISOString(),
  status: 'reserved',
  ...over,
})

describe('weekDays', () => {
  it('どの曜日を渡しても、その週の月曜から日曜までの 7 日を返す', () => {
    // 2026-12-16 は水曜日
    const days = weekDays(new Date(2026, 11, 16, 15, 30))

    expect(days).toHaveLength(7)
    expect(days[0]).toEqual(new Date(2026, 11, 14)) // 月曜 0:00
    expect(days[6]).toEqual(new Date(2026, 11, 20)) // 日曜 0:00
  })

  it('日曜日は、その日で終わる週に属する', () => {
    const days = weekDays(new Date(2026, 11, 20, 9, 0))

    expect(days[0]).toEqual(new Date(2026, 11, 14))
  })
})

describe('reservationsOnDay', () => {
  const day = new Date(2026, 11, 14)

  it('その車のその日にかかる予約だけを返す', () => {
    const mine = reservation({ id: 'a' })
    const otherCar = reservation({ id: 'b', carId: 'c2' })
    const otherDay = reservation({
      id: 'c',
      start: new Date(2026, 11, 15, 10).toISOString(),
      end: new Date(2026, 11, 15, 12).toISOString(),
    })

    expect(reservationsOnDay([mine, otherCar, otherDay], 'c1', day).map((r) => r.id)).toEqual(['a'])
  })

  it('日をまたぐ予約は、またがる両方の日に出る', () => {
    const overnight = reservation({
      start: new Date(2026, 11, 14, 22).toISOString(),
      end: new Date(2026, 11, 15, 6).toISOString(),
    })

    expect(reservationsOnDay([overnight], 'c1', new Date(2026, 11, 14))).toHaveLength(1)
    expect(reservationsOnDay([overnight], 'c1', new Date(2026, 11, 15))).toHaveLength(1)
    expect(reservationsOnDay([overnight], 'c1', new Date(2026, 11, 16))).toHaveLength(0)
  })

  it('翌日 0:00 ちょうどで終わる予約は、翌日には出ない', () => {
    const untilMidnight = reservation({
      start: new Date(2026, 11, 14, 20).toISOString(),
      end: new Date(2026, 11, 15, 0, 0).toISOString(),
    })

    expect(reservationsOnDay([untilMidnight], 'c1', new Date(2026, 11, 15))).toHaveLength(0)
  })

  it('キャンセル済みの予約は出さない', () => {
    expect(reservationsOnDay([reservation({ status: 'cancelled' })], 'c1', day)).toHaveLength(0)
  })

  it('開始時刻の早い順に並べる', () => {
    const late = reservation({
      id: 'late',
      start: new Date(2026, 11, 14, 15).toISOString(),
      end: new Date(2026, 11, 14, 17).toISOString(),
    })
    const early = reservation({ id: 'early' })

    expect(reservationsOnDay([late, early], 'c1', day).map((r) => r.id)).toEqual(['early', 'late'])
  })
})

describe('weekRange', () => {
  it('weekRange は、週の初日 0 時から、最終日の翌日 0 時までを返す', () => {
    const { from, to } = weekRange(weekDays(new Date(2026, 11, 16)))

    expect(from).toEqual(new Date(2026, 11, 14))
    expect(to).toEqual(new Date(2026, 11, 21))
  })
})

describe('formatWeekRange', () => {
  it('formatWeekRange は、初日と最終日を「月/日 – 月/日」で返す', () => {
    expect(formatWeekRange(weekDays(new Date(2026, 11, 16)))).toBe('12/14 – 12/20')
  })

  it('formatWeekRange は、月をまたぐ週でも、それぞれの月で表す', () => {
    expect(formatWeekRange(weekDays(new Date(2026, 11, 30)))).toBe('12/28 – 1/3')
  })
})
