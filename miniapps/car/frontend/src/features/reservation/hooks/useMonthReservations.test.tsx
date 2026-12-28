import { act, renderHook, waitFor } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'

import type { CarHttpClient } from '../types'
import { useMonthReservations } from './useMonthReservations'

const car = { id: 'c1', circleId: 'k1', name: 'プリウス', plateNumber: 'a', available: true }
const reservation = {
  id: 'r1', carId: 'c1', circleId: 'k1', memberId: 'm1', status: 'reserved',
  start: new Date(2026, 11, 16, 9).toISOString(),
  end: new Date(2026, 11, 16, 11).toISOString(),
}
const mineOnly = { ...reservation, id: 'r2' }

const entry = { ...reservation, id: 'w1', status: 'waiting', createdAt: reservation.start }

const week = (monday: Date) => Array.from({ length: 7 }, (_, i) => new Date(monday.getFullYear(), monday.getMonth(), monday.getDate() + i))
const thisWeek = week(new Date(2026, 11, 14))

function fakeClient(): CarHttpClient {
  return {
    get: vi.fn(async (path: string) =>
      path.endsWith('/cars')
        ? { cars: [car] }
        : path.endsWith('/waitlist/mine')
          ? { waitlist: [entry] }
          : path.endsWith('/mine')
          ? { reservations: [mineOnly] }
          : { reservations: [reservation] },
    ),
    post: vi.fn(),
  }
}

function renderLoadedHook(client: CarHttpClient, days = thisWeek) {
  return renderHook(({ d }) => useMonthReservations('k1', client, d), { initialProps: { d: days } })
}

describe('useMonthReservations', () => {
  it('useMonthReservations は、渡された日の範囲の車・予約・自分の予約・キャンセル待ちを取得して返す', async () => {
    const client = fakeClient()
    const { result } = renderLoadedHook(client)

    await waitFor(() => expect(result.current.cars).toEqual([car]))
    expect(result.current.reservations).toEqual([reservation])
    expect(result.current.mine).toEqual([mineOnly])
    expect(result.current.myWaitlist).toEqual([entry])
    expect(result.current.loadError).toBeNull()
  })

  it('useMonthReservations は、渡された日の範囲が変わると、その範囲の予約を取り直す', async () => {
    const client = fakeClient()
    const { result, rerender } = renderLoadedHook(client)
    await waitFor(() => expect(result.current.cars).toHaveLength(1))

    rerender({ d: week(new Date(2026, 11, 21)) })

    await waitFor(() =>
      expect(client.get).toHaveBeenCalledWith('/circles/k1/reservations', {
        from: new Date(2026, 11, 21).toISOString(),
        to: new Date(2026, 11, 28).toISOString(),
      }),
    )
  })

  it('useMonthReservations は、取得に失敗したとき loadError を返す', async () => {
    const client: CarHttpClient = { get: vi.fn().mockRejectedValue(new Error('x')), post: vi.fn() }
    const { result } = renderLoadedHook(client)

    await waitFor(() => expect(result.current.loadError).toContain('読み込めませんでした'))
  })

  it('reload は、取得に失敗したあと取り直せたら loadError を消す', async () => {
    const client = fakeClient()
    vi.mocked(client.get).mockRejectedValueOnce(new Error('x'))
    const { result } = renderLoadedHook(client)
    await waitFor(() => expect(result.current.loadError).not.toBeNull())

    await act(() => result.current.reload())

    expect(result.current.loadError).toBeNull()
    expect(result.current.cars).toEqual([car])
  })

  it('reload は、今の範囲の車・予約・自分の予約・キャンセル待ちを取り直す', async () => {
    const client = fakeClient()
    const { result } = renderLoadedHook(client)
    await waitFor(() => expect(result.current.cars).toHaveLength(1))
    const before = vi.mocked(client.get).mock.calls.length

    await act(() => result.current.reload())

    expect(vi.mocked(client.get).mock.calls.length).toBe(before + 4)
  })
})
