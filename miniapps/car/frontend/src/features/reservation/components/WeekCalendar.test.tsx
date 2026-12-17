import { render, screen, within } from '@testing-library/react'
import { describe, expect, it } from 'vitest'

import type { Car, Reservation } from '../types'
import { WeekCalendar } from './WeekCalendar'

const cars: Car[] = [
  { id: 'c1', circleId: 'k1', name: 'プリウス', plateNumber: '品川 300 あ 1234', available: true },
  { id: 'c2', circleId: 'k1', name: 'ハイエース', plateNumber: '品川 300 い 5678', available: true },
]
const days = Array.from({ length: 7 }, (_, i) => new Date(2026, 11, 14 + i))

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

describe('WeekCalendar', () => {
  it('車ごとに 1 行、日付ごとに 1 列で表示する', () => {
    render(<WeekCalendar days={days} cars={cars} reservations={[]} />)

    expect(screen.getByRole('rowheader', { name: /プリウス/ })).toBeInTheDocument()
    expect(screen.getByRole('rowheader', { name: /ハイエース/ })).toBeInTheDocument()
    expect(screen.getAllByRole('columnheader')).toHaveLength(8) // 車の列 + 7 日
    expect(screen.getByRole('columnheader', { name: /12\/14/ })).toBeInTheDocument()
  })

  it('予約は、その車の行・その日の列に時間帯で表示する', () => {
    render(<WeekCalendar days={days} cars={cars} reservations={[reservation({})]} />)

    const row = screen.getByRole('row', { name: /プリウス/ })
    expect(within(row).getByText('10:00–12:30')).toBeInTheDocument()
    const other = screen.getByRole('row', { name: /ハイエース/ })
    expect(within(other).queryByText('10:00–12:30')).not.toBeInTheDocument()
  })

  it('予約には、予約した人の表示名を添える', () => {
    render(<WeekCalendar days={days} cars={cars} reservations={[reservation({ memberName: 'たろう' })]} />)

    const row = screen.getByRole('row', { name: /プリウス/ })
    expect(within(row).getByText('たろう')).toBeInTheDocument()
    expect(within(row).getByText('10:00–12:30')).toBeInTheDocument()
  })

  it('表示名が分からない予約は、時間帯だけを表示する', () => {
    render(<WeekCalendar days={days} cars={cars} reservations={[reservation({})]} />)

    expect(screen.getByText('10:00–12:30')).toBeInTheDocument()
  })

  it('日をまたぐ予約は、日ごとに切り取った時間帯で表示する', () => {
    const overnight = reservation({
      start: new Date(2026, 11, 14, 22, 0).toISOString(),
      end: new Date(2026, 11, 15, 6, 0).toISOString(),
    })
    render(<WeekCalendar days={days} cars={cars} reservations={[overnight]} />)

    expect(screen.getByText('22:00–24:00')).toBeInTheDocument()
    expect(screen.getByText('00:00–06:00')).toBeInTheDocument()
  })

  it('車がないときは、車が登録されていないことを伝える', () => {
    render(<WeekCalendar days={days} cars={[]} reservations={[]} />)

    expect(screen.getByText('このサークルには、まだ車が登録されていません')).toBeInTheDocument()
  })
})
