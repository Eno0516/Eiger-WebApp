import { describe, expect, it, vi } from 'vitest'

import type { CarHttpClient } from '../types'
import { createCarApi, errorMessage } from './carApi'

const fakeClient = (): CarHttpClient => ({
  get: vi.fn().mockResolvedValue({}),
  post: vi.fn().mockResolvedValue({}),
})

describe('createCarApi', () => {
  it('車の一覧は、サークルの車一覧を取得し cars を返す', async () => {
    const client = fakeClient()
    vi.mocked(client.get).mockResolvedValue({ cars: [{ id: 'c1' }] })

    const cars = await createCarApi(client).listCars('k1')

    expect(client.get).toHaveBeenCalledWith('/circles/k1/cars')
    expect(cars).toEqual([{ id: 'c1' }])
  })

  it('予約の一覧は、期間を RFC3339 で指定して取得し reservations を返す', async () => {
    const client = fakeClient()
    vi.mocked(client.get).mockResolvedValue({ reservations: [{ id: 'r1' }] })
    const from = new Date('2026-12-13T15:00:00Z')
    const to = new Date('2026-12-20T15:00:00Z')

    const list = await createCarApi(client).listReservations('k1', from, to)

    expect(client.get).toHaveBeenCalledWith('/circles/k1/reservations', {
      from: '2026-12-13T15:00:00.000Z',
      to: '2026-12-20T15:00:00.000Z',
    })
    expect(list).toEqual([{ id: 'r1' }])
  })

  it('予約の作成は、車を指定して開始と終了を送る', async () => {
    const client = fakeClient()
    const start = new Date('2026-12-14T01:00:00Z')
    const end = new Date('2026-12-14T03:00:00Z')

    await createCarApi(client).createReservation('c1', start, end)

    expect(client.post).toHaveBeenCalledWith('/cars/c1/reservations', {
      start: '2026-12-14T01:00:00.000Z',
      end: '2026-12-14T03:00:00.000Z',
    })
  })
})

describe('errorMessage', () => {
  it('時間帯が重なったときは、重なっていると伝える', () => {
    expect(errorMessage({ code: 'RESERVATION_CONFLICT', message: 'x' })).toContain('すでに')
  })

  it('過去の時間帯のときは、過去は予約できないと伝える', () => {
    expect(errorMessage({ code: 'PAST_PERIOD', message: 'x' })).toContain('過去')
  })

  it('知らないエラーは、汎用のメッセージにする', () => {
    expect(errorMessage(new Error('boom'))).toBe('予約に失敗しました。もう一度お試しください。')
  })
})
