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

  it('自分の予約は、サークルの mine を取得し reservations を返す', async () => {
    const client = fakeClient()
    vi.mocked(client.get).mockResolvedValue({ reservations: [{ id: 'r1' }] })

    const list = await createCarApi(client).listMine('k1')

    expect(client.get).toHaveBeenCalledWith('/circles/k1/reservations/mine')
    expect(list).toEqual([{ id: 'r1' }])
  })

  it('キャンセル・利用開始は、予約を指定して POST する', async () => {
    const client = fakeClient()
    const api = createCarApi(client)

    await api.cancel('r1')
    await api.start('r2')

    expect(client.post).toHaveBeenCalledWith('/reservations/r1/cancel')
    expect(client.post).toHaveBeenCalledWith('/reservations/r2/start')
  })

  it('日時の変更は、予約を指定して新しい開始と終了を送る', async () => {
    const client = fakeClient()

    await createCarApi(client).reschedule('r1', new Date('2026-12-14T01:00:00Z'), new Date('2026-12-14T03:00:00Z'))

    expect(client.post).toHaveBeenCalledWith('/reservations/r1/reschedule', {
      start: '2026-12-14T01:00:00.000Z',
      end: '2026-12-14T03:00:00.000Z',
    })
  })

  it('返却は、走行距離・メモ・駐車位置を送る', async () => {
    const client = fakeClient()

    await createCarApi(client).returnCar('r1', { distanceKm: 12, note: '問題なし', parkingLink: 'https://maps.example/x' })

    expect(client.post).toHaveBeenCalledWith('/reservations/r1/return', {
      distanceKm: 12,
      note: '問題なし',
      parkingLink: 'https://maps.example/x',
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

  it('自分の予約でないときは、自分の予約だけ操作できると伝える', () => {
    expect(errorMessage({ code: 'NOT_OWNER', message: 'x' })).toContain('自分の予約')
  })

  it('知らないエラーは、汎用のメッセージにする', () => {
    expect(errorMessage(new Error('boom'))).toBe('操作に失敗しました。もう一度お試しください。')
  })
})
