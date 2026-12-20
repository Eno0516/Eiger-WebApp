import { act, renderHook, waitFor } from '@testing-library/react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

import type { CarHttpClient } from '../types'
import { useWeekReservations } from './useWeekReservations'

const car = { id: 'c1', circleId: 'k1', name: 'プリウス', plateNumber: 'a', available: true }
const reservation = {
  id: 'r1', carId: 'c1', circleId: 'k1', memberId: 'm1', status: 'reserved',
  start: new Date(2026, 11, 16, 9).toISOString(),
  end: new Date(2026, 11, 16, 11).toISOString(),
}

function fakeClient(opts: { reservations?: unknown[]; mine?: unknown[] } = {}): CarHttpClient {
  const { reservations = [reservation], mine = [reservation] } = opts
  return {
    get: vi.fn(async (path: string) =>
      path.endsWith('/cars') ? { cars: [car] } : path.endsWith('/mine') ? { reservations: mine } : { reservations },
    ),
    post: vi.fn().mockResolvedValue({}),
  }
}

const getCount = (client: CarHttpClient) => vi.mocked(client.get).mock.calls.length

async function renderLoadedHook(client: CarHttpClient) {
  const hook = renderHook(() => useWeekReservations('k1', client))
  await waitFor(() => expect(hook.result.current.cars).toHaveLength(1))
  return hook
}

describe('useWeekReservations', () => {
  beforeEach(() => {
    vi.useFakeTimers({ toFake: ['Date'] })
    vi.setSystemTime(new Date(2026, 11, 16, 8, 0)) // 水曜。週は月曜(12/14)始まり
  })
  afterEach(() => vi.useRealTimers())

  describe('読み込み', () => {
    it('useWeekReservations は、今日を含む週の車・予約・自分の予約を取得して返す', async () => {
      const client = fakeClient()
      const { result } = await renderLoadedHook(client)

      expect(result.current.days).toHaveLength(7)
      expect(result.current.days[0]).toEqual(new Date(2026, 11, 14))
      expect(result.current.reservations).toEqual([reservation])
      expect(result.current.mine).toEqual([reservation])
      expect(client.get).toHaveBeenCalledWith(
        '/circles/k1/reservations',
        { from: new Date(2026, 11, 14).toISOString(), to: new Date(2026, 11, 21).toISOString() },
      )
    })

    it('useWeekReservations は、取得に失敗したとき loadError を返す', async () => {
      const client: CarHttpClient = { get: vi.fn().mockRejectedValue(new Error('x')), post: vi.fn() }
      const { result } = renderHook(() => useWeekReservations('k1', client))

      await waitFor(() => expect(result.current.loadError).toContain('読み込めませんでした'))
    })

    it('useWeekReservations は、取得に失敗したあと取り直せたら loadError を消す', async () => {
      const client = fakeClient()
      vi.mocked(client.get).mockRejectedValueOnce(new Error('x'))
      const { result } = renderHook(() => useWeekReservations('k1', client))
      await waitFor(() => expect(result.current.loadError).not.toBeNull())

      act(() => result.current.nextWeek())

      await waitFor(() => expect(result.current.loadError).toBeNull())
    })
  })

  describe('週の移動', () => {
    it('prevWeek は、前の週を取り直す', async () => {
      const client = fakeClient()
      const { result } = await renderLoadedHook(client)

      act(() => result.current.prevWeek())

      await waitFor(() => expect(result.current.days[0]).toEqual(new Date(2026, 11, 7)))
      expect(client.get).toHaveBeenCalledWith(
        '/circles/k1/reservations',
        { from: new Date(2026, 11, 7).toISOString(), to: new Date(2026, 11, 14).toISOString() },
      )
    })

    it('nextWeek は、翌週を取り直す', async () => {
      const client = fakeClient()
      const { result } = await renderLoadedHook(client)

      act(() => result.current.nextWeek())

      await waitFor(() => expect(result.current.days[0]).toEqual(new Date(2026, 11, 21)))
    })
  })

  describe('予約の作成', () => {
    it('create は、車と日時を送って予約を作り、取り直す', async () => {
      const client = fakeClient()
      const { result } = await renderLoadedHook(client)
      const before = getCount(client)
      const start = new Date(2026, 11, 17, 10)
      const end = new Date(2026, 11, 17, 12)

      await act(() => result.current.create('c1', start, end))

      expect(client.post).toHaveBeenCalledWith('/cars/c1/reservations', {
        start: start.toISOString(),
        end: end.toISOString(),
      })
      expect(getCount(client)).toBeGreaterThan(before)
      expect(result.current.createError).toBeNull()
      expect(result.current.isSubmitting).toBe(false)
    })

    it('create は、失敗したとき理由を createError に入れ、取り直さない', async () => {
      const client = fakeClient()
      vi.mocked(client.post).mockRejectedValue({ code: 'RESERVATION_CONFLICT', message: 'x' })
      const { result } = await renderLoadedHook(client)
      const before = getCount(client)

      await act(() => result.current.create('c1', new Date(2026, 11, 17, 10), new Date(2026, 11, 17, 12)))

      expect(result.current.createError).toContain('すでに')
      expect(result.current.isSubmitting).toBe(false)
      expect(getCount(client)).toBe(before)
    })

    it('create は、始めるときに前の createError を消す', async () => {
      const client = fakeClient()
      vi.mocked(client.post).mockRejectedValueOnce({ code: 'PAST_PERIOD', message: 'x' })
      const { result } = await renderLoadedHook(client)
      const start = new Date(2026, 11, 17, 10)
      const end = new Date(2026, 11, 17, 12)
      await act(() => result.current.create('c1', start, end))
      expect(result.current.createError).not.toBeNull()

      await act(() => result.current.create('c1', start, end))

      expect(result.current.createError).toBeNull()
    })
  })

  describe('自分の予約への操作', () => {
    it('cancel は、キャンセルを送って取り直す', async () => {
      const client = fakeClient()
      const { result } = await renderLoadedHook(client)
      const before = getCount(client)

      await act(() => result.current.cancel('r1'))

      expect(client.post).toHaveBeenCalledWith('/reservations/r1/cancel')
      expect(getCount(client)).toBeGreaterThan(before)
    })

    it('start は、利用開始を送って取り直す', async () => {
      const client = fakeClient()
      const { result } = await renderLoadedHook(client)
      const before = getCount(client)

      await act(() => result.current.start('r1'))

      expect(client.post).toHaveBeenCalledWith('/reservations/r1/start')
      expect(getCount(client)).toBeGreaterThan(before)
    })

    it('reschedule は、新しい日時を送って取り直す', async () => {
      const client = fakeClient()
      const { result } = await renderLoadedHook(client)
      const before = getCount(client)
      const start = new Date(2026, 11, 18, 10)
      const end = new Date(2026, 11, 18, 12)

      await act(() => result.current.reschedule('r1', start, end))

      expect(client.post).toHaveBeenCalledWith('/reservations/r1/reschedule', {
        start: start.toISOString(),
        end: end.toISOString(),
      })
      expect(getCount(client)).toBeGreaterThan(before)
    })

    it('returnCar は、走行距離などを送って返却し、取り直す', async () => {
      const client = fakeClient()
      const { result } = await renderLoadedHook(client)
      const before = getCount(client)
      const input = { distanceKm: 12, note: '問題なし', parkingLink: 'https://maps.example/x' }

      await act(() => result.current.returnCar('r1', input))

      expect(client.post).toHaveBeenCalledWith('/reservations/r1/return', input)
      expect(getCount(client)).toBeGreaterThan(before)
    })

    it('cancel は、失敗したとき理由を actionError に入れ、取り直さない', async () => {
      const client = fakeClient()
      vi.mocked(client.post).mockRejectedValue({ code: 'INVALID_STATUS', message: 'x' })
      const { result } = await renderLoadedHook(client)
      const before = getCount(client)

      await act(() => result.current.cancel('r1'))

      expect(result.current.actionError).toContain('今の状態では')
      expect(getCount(client)).toBe(before)
    })

    it('cancel は、始めるときに前の actionError を消す', async () => {
      const client = fakeClient()
      vi.mocked(client.post).mockRejectedValueOnce({ code: 'INVALID_STATUS', message: 'x' })
      const { result } = await renderLoadedHook(client)
      await act(() => result.current.cancel('r1'))
      expect(result.current.actionError).not.toBeNull()

      await act(() => result.current.cancel('r1'))

      expect(result.current.actionError).toBeNull()
    })
  })
})
