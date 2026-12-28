import { describe, expect, it, vi } from 'vitest'

import type { CarApi } from './carApi'
import { fetchWeek } from './fetchWeek'

const car = { id: 'c1', circleId: 'k1', name: 'プリウス', plateNumber: 'a', available: true }
const reservation = { id: 'r1', carId: 'c1', circleId: 'k1', memberId: 'm1', status: 'reserved', start: 's', end: 'e' }
const entry = { ...reservation, id: 'w1', status: 'waiting', createdAt: 's' }
const days = Array.from({ length: 7 }, (_, i) => new Date(2026, 11, 14 + i))

function fakeApi(): CarApi {
  return {
    listCars: vi.fn().mockResolvedValue([car]),
    listReservations: vi.fn().mockResolvedValue([reservation]),
    listMine: vi.fn().mockResolvedValue([reservation]),
    listMyWaitlist: vi.fn().mockResolvedValue([entry]),
  } as unknown as CarApi
}

describe('fetchWeek', () => {
  it('fetchWeek は、車・その週の予約・自分の予約・自分のキャンセル待ちをまとめて返す', async () => {
    const week = await fetchWeek(fakeApi(), 'k1', days)

    expect(week).toEqual({ cars: [car], reservations: [reservation], mine: [reservation], myWaitlist: [entry] })
  })

  it('fetchWeek は、週の初日から、最終日の翌日 0 時までの予約を取る', async () => {
    const api = fakeApi()

    await fetchWeek(api, 'k1', days)

    expect(api.listReservations).toHaveBeenCalledWith('k1', new Date(2026, 11, 14), new Date(2026, 11, 21))
  })

  it('fetchWeek は、どれか 1 つの取得に失敗したら失敗する', async () => {
    const api = fakeApi()
    vi.mocked(api.listMine).mockRejectedValue(new Error('x'))

    await expect(fetchWeek(api, 'k1', days)).rejects.toThrow('x')
  })
})
