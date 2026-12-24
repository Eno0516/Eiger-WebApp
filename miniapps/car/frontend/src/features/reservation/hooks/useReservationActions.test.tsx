import { act, renderHook } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'

import type { CarHttpClient } from '../types'
import { useReservationActions } from './useReservationActions'

function setup(post: CarHttpClient['post'] = vi.fn().mockResolvedValue({})) {
  const client: CarHttpClient = { get: vi.fn(), post }
  const onChanged = vi.fn()
  const hook = renderHook(() => useReservationActions(client, { onChanged }))
  return { client, onChanged, ...hook }
}

describe('useReservationActions', () => {
  it('cancel は、キャンセルを送って onChanged を呼ぶ', async () => {
    const { client, onChanged, result } = setup()

    await act(() => result.current.cancel('r1'))

    expect(client.post).toHaveBeenCalledWith('/reservations/r1/cancel')
    expect(onChanged).toHaveBeenCalledTimes(1)
  })

  it('start は、利用開始を送って onChanged を呼ぶ', async () => {
    const { client, onChanged, result } = setup()

    await act(() => result.current.start('r1'))

    expect(client.post).toHaveBeenCalledWith('/reservations/r1/start')
    expect(onChanged).toHaveBeenCalledTimes(1)
  })

  it('reschedule は、新しい日時を送って onChanged を呼ぶ', async () => {
    const { client, onChanged, result } = setup()
    const start = new Date(2026, 11, 18, 10)
    const end = new Date(2026, 11, 18, 12)

    await act(() => result.current.reschedule('r1', start, end))

    expect(client.post).toHaveBeenCalledWith('/reservations/r1/reschedule', {
      start: start.toISOString(),
      end: end.toISOString(),
    })
    expect(onChanged).toHaveBeenCalledTimes(1)
  })

  it('reschedule は、成功したら true を返す（呼び出し側が入力を閉じる合図になる）', async () => {
    const { result } = setup()

    let ok: boolean | undefined
    await act(async () => {
      ok = await result.current.reschedule('r1', new Date(2026, 11, 18, 10), new Date(2026, 11, 18, 12))
    })

    expect(ok).toBe(true)
  })

  it('reschedule は、失敗したら false を返す（入力は開いたままにできる）', async () => {
    const { result } = setup(vi.fn().mockRejectedValue({ code: 'RESERVATION_CONFLICT', message: 'x' }))

    let ok: boolean | undefined
    await act(async () => {
      ok = await result.current.reschedule('r1', new Date(2026, 11, 18, 10), new Date(2026, 11, 18, 12))
    })

    expect(ok).toBe(false)
  })

  it('returnCar は、走行距離などを送って返却し、onChanged を呼ぶ', async () => {
    const { client, onChanged, result } = setup()
    const input = { distanceKm: 12, note: '問題なし', parkingLink: 'https://maps.example/x' }

    await act(() => result.current.returnCar('r1', input))

    expect(client.post).toHaveBeenCalledWith('/reservations/r1/return', input)
    expect(onChanged).toHaveBeenCalledTimes(1)
  })

  it('cancel は、失敗したとき理由を actionError に入れ、onChanged を呼ばない', async () => {
    const { onChanged, result } = setup(vi.fn().mockRejectedValue({ code: 'INVALID_STATUS', message: 'x' }))

    await act(() => result.current.cancel('r1'))

    expect(result.current.actionError).toContain('今の状態では')
    expect(onChanged).not.toHaveBeenCalled()
  })

  it('cancel は、始めるときに前の actionError を消す', async () => {
    const { result } = setup(
      vi.fn().mockRejectedValueOnce({ code: 'INVALID_STATUS', message: 'x' }).mockResolvedValue({}),
    )
    await act(() => result.current.cancel('r1'))
    expect(result.current.actionError).not.toBeNull()

    await act(() => result.current.cancel('r1'))

    expect(result.current.actionError).toBeNull()
  })
})
