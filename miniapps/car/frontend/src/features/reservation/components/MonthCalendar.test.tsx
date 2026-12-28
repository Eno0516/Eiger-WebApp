import { render, screen, within } from '@testing-library/react'
import { describe, expect, it } from 'vitest'

import type { Car, Reservation } from '../types'
import { monthWeeks } from '../utils/month'
import { MonthCalendar } from './MonthCalendar'

const cars: Car[] = [
  { id: 'c1', circleId: 'k1', name: 'プリウス', plateNumber: '品川 300 あ 1234', available: true },
  { id: 'c2', circleId: 'k1', name: 'ハイエース', plateNumber: '品川 300 い 5678', available: true },
]
const month = new Date(2026, 11, 1)
const weeks = monthWeeks(month)

const reservation = (over: Partial<Reservation>): Reservation => ({
  id: 'r1',
  carId: 'c1',
  circleId: 'k1',
  memberId: 'm1',
  start: new Date(2026, 11, 14, 10, 0).toISOString(),
  end: new Date(2026, 11, 14, 12, 30).toISOString(),
  status: 'reserved',
  ...over,
})

const dayCell = (label: string) => screen.getByRole('cell', { name: new RegExp(`^${label}`) })

describe('MonthCalendar', () => {
  it('曜日を列、週を行にした月のカレンダーを表示する', () => {
    render(<MonthCalendar month={month} weeks={weeks} cars={cars} reservations={[]} />)

    const headers = screen.getAllByRole('columnheader').map((h) => h.textContent)
    expect(headers).toEqual(['月', '火', '水', '木', '金', '土', '日'])
    expect(screen.getAllByRole('row')).toHaveLength(1 + weeks.length) // 見出し + 週
  })

  it('予約は、その日のマスに車の名前・時間帯・借りた人の名前で表示する', () => {
    render(<MonthCalendar month={month} weeks={weeks} cars={cars} reservations={[reservation({ memberName: '山田' })]} />)

    const cell = dayCell('12/14')
    expect(within(cell).getByText(/プリウス/)).toBeInTheDocument()
    expect(within(cell).getByText(/10:00–12:30/)).toBeInTheDocument()
    expect(within(cell).getByText(/山田/)).toBeInTheDocument()
    expect(within(dayCell('12/15')).queryByText(/プリウス/)).not.toBeInTheDocument()
  })

  it('複数日にまたがる予約は、かかる日それぞれに表示する', () => {
    const overnight = reservation({
      start: new Date(2026, 11, 14, 20, 0).toISOString(),
      end: new Date(2026, 11, 15, 9, 0).toISOString(),
    })
    render(<MonthCalendar month={month} weeks={weeks} cars={cars} reservations={[overnight]} />)

    expect(within(dayCell('12/14')).getByText(/20:00–24:00/)).toBeInTheDocument()
    expect(within(dayCell('12/15')).getByText(/00:00–09:00/)).toBeInTheDocument()
  })

  it('キャンセル済みの予約は表示しない', () => {
    render(<MonthCalendar month={month} weeks={weeks} cars={cars} reservations={[reservation({ status: 'cancelled' })]} />)

    expect(within(dayCell('12/14')).queryByText(/プリウス/)).not.toBeInTheDocument()
  })

  it('車が 1 台もないときは、その旨を表示する', () => {
    render(<MonthCalendar month={month} weeks={weeks} cars={[]} reservations={[]} />)

    expect(screen.getByText('このサークルには、まだ車が登録されていません')).toBeInTheDocument()
  })
})
