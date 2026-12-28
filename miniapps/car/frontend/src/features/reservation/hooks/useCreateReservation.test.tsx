import { act, renderHook } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'

import type { CarHttpClient } from '../types'
import { useCreateReservation } from './useCreateReservation'

function setup(post: CarHttpClient['post'] = vi.fn().mockResolvedValue({})) {
  const client: CarHttpClient = { get: vi.fn(), post }
  const onChanged = vi.fn()
  const hook = renderHook(() => useCreateReservation(client, { onChanged }))
  return { client, onChanged, ...hook }
}

const start = new Date(2026, 11, 17, 10)
const end = new Date(2026, 11, 17, 12)

describe('useCreateReservation', () => {
  it('create は、車と日時を送って予約を作り、onChanged を呼ぶ', async () => {
    const { client, onChanged, result } = setup()

    await act(() => result.current.create('c1', start, end))

    expect(client.post).toHaveBeenCalledWith('/cars/c1/reservations', {
      start: start.toISOString(),
      end: end.toISOString(),
    })
    expect(onChanged).toHaveBeenCalledTimes(1)
    expect(result.current.createError).toBeNull()
    expect(result.current.isSubmitting).toBe(false)
  })

  it('create は、失敗したとき理由を createError に入れ、onChanged を呼ばない', async () => {
    const { onChanged, result } = setup(vi.fn().mockRejectedValue({ code: 'RESERVATION_CONFLICT', message: 'x' }))

    await act(() => result.current.create('c1', start, end))

    expect(result.current.createError).toContain('すでに')
    expect(result.current.isSubmitting).toBe(false)
    expect(onChanged).not.toHaveBeenCalled()
  })

  it('create は、送信中は isSubmitting を true にする', async () => {
    let finish: (v: unknown) => void = () => {}
    const { result } = setup(vi.fn(() => new Promise((resolve) => (finish = resolve))))

    let pending: Promise<void> = Promise.resolve()
    act(() => {
      pending = result.current.create('c1', start, end)
    })
    expect(result.current.isSubmitting).toBe(true)

    await act(async () => {
      finish({})
      await pending
    })
    expect(result.current.isSubmitting).toBe(false)
  })

  it('create は、始めるときに前の createError を消す', async () => {
    const { result } = setup(
      vi.fn().mockRejectedValueOnce({ code: 'PAST_PERIOD', message: 'x' }).mockResolvedValue({}),
    )
    await act(() => result.current.create('c1', start, end))
    expect(result.current.createError).not.toBeNull()

    await act(() => result.current.create('c1', start, end))

    expect(result.current.createError).toBeNull()
  })

  it('create は、時間帯が重なって失敗したときだけ、canWaitlist を true にする', async () => {
    const { result } = setup(
      vi.fn().mockRejectedValueOnce({ code: 'RESERVATION_CONFLICT' }).mockRejectedValue({ code: 'PAST_PERIOD' }),
    )

    await act(() => result.current.create('c1', start, end))
    expect(result.current.canWaitlist).toBe(true)

    await act(() => result.current.create('c1', start, end))
    expect(result.current.canWaitlist).toBe(false)
  })

  it('waitlist は、キャンセル待ちを申請して onChanged を呼び、申請できたことを createNotice に入れる', async () => {
    const { client, onChanged, result } = setup()

    await act(() => result.current.waitlist('c1', start, end))

    expect(client.post).toHaveBeenCalledWith('/cars/c1/waitlist', {
      start: start.toISOString(),
      end: end.toISOString(),
    })
    expect(onChanged).toHaveBeenCalledTimes(1)
    expect(result.current.createNotice).toContain('キャンセル待ちを申請しました')
  })

  it('waitlist は、失敗したとき理由を createError に入れ、onChanged を呼ばない', async () => {
    const { onChanged, result } = setup(vi.fn().mockRejectedValue({ code: 'ALREADY_WAITLISTED' }))

    await act(() => result.current.waitlist('c1', start, end))

    expect(result.current.createError).toContain('すでにキャンセル待ち')
    expect(onChanged).not.toHaveBeenCalled()
  })
})
