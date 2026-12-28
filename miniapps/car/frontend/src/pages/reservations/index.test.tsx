import { render, screen, waitFor, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

import type { CarHttpClient } from '../../features/reservation'
import { ReservationsPage } from './index'

const cars = [{ id: 'c1', circleId: 'k1', name: 'プリウス', plateNumber: 'a', available: true }]
const existing = {
  id: 'r1', carId: 'c1', circleId: 'k1', memberId: 'm1', status: 'reserved',
  start: new Date(2026, 11, 16, 9, 0).toISOString(),
  end: new Date(2026, 11, 16, 11, 0).toISOString(),
}

function fakeClient(reservations: unknown[] = [existing], mine: unknown[] = [], waitlist: unknown[] = []): CarHttpClient {
  return {
    get: vi.fn(async (path: string) =>
      path.endsWith('/cars')
        ? { cars }
        : path.endsWith('/waitlist/mine')
          ? { waitlist }
          : path.endsWith('/mine')
            ? { reservations: mine }
            : { reservations },
    ),
    post: vi.fn().mockResolvedValue({}),
  }
}

describe('ReservationsPage', () => {
  beforeEach(() => {
    vi.useFakeTimers({ toFake: ['Date'] })
    vi.setSystemTime(new Date(2026, 11, 16, 8, 0)) // 水曜
  })
  afterEach(() => vi.useRealTimers())

  it('今月の予約を、月のカレンダーのその日のマスに表示する', async () => {
    render(<ReservationsPage circleId="k1" client={fakeClient()} />)

    expect(screen.getByText('2026年12月')).toBeInTheDocument()
    const cell = await screen.findByRole('cell', { name: /^12\/16/ })
    expect(await within(cell).findByText(/09:00–11:00/)).toBeInTheDocument()
  })

  it('今月のカレンダーに並ぶ日の範囲で、予約を取得する', async () => {
    const client = fakeClient([])
    render(<ReservationsPage circleId="k1" client={client} />)

    await waitFor(() =>
      expect(client.get).toHaveBeenCalledWith('/circles/k1/reservations', {
        from: new Date(2026, 10, 30).toISOString(), // 12/1 を含む週の月曜
        to: new Date(2027, 0, 4).toISOString(), // 12/31 を含む週の日曜の翌日
      }),
    )
  })

  it('「次の月」で、翌月の予約を取り直す', async () => {
    const client = fakeClient([])
    render(<ReservationsPage circleId="k1" client={client} />)
    await screen.findByRole('cell', { name: /^12\/16/ })

    await userEvent.click(screen.getByRole('button', { name: '次の月' }))

    expect(screen.getByText('2027年1月')).toBeInTheDocument()
    await waitFor(() =>
      expect(client.get).toHaveBeenCalledWith(
        '/circles/k1/reservations',
        expect.objectContaining({ from: new Date(2026, 11, 28).toISOString() }), // 1/1 を含む週の月曜
      ),
    )
  })

  it('予約フォームを送ると予約が作られ、カレンダーを取り直す', async () => {
    const client = fakeClient()
    render(<ReservationsPage circleId="k1" client={client} />)
    await screen.findByRole('button', { name: '予約する' }) // 車を読み込むとフォームが出る
    const before = vi.mocked(client.get).mock.calls.length

    await userEvent.type(screen.getByLabelText('開始'), '2026-12-17T10:00')
    await userEvent.type(screen.getByLabelText('終了'), '2026-12-17T12:00')
    await userEvent.click(screen.getByRole('button', { name: '予約する' }))

    await waitFor(() =>
      expect(client.post).toHaveBeenCalledWith('/cars/c1/reservations', {
        start: new Date(2026, 11, 17, 10).toISOString(),
        end: new Date(2026, 11, 17, 12).toISOString(),
      }),
    )
    await waitFor(() => expect(vi.mocked(client.get).mock.calls.length).toBeGreaterThan(before))
  })

  it('時間帯が重なって予約できなかったときは、その理由を表示する', async () => {
    const client = fakeClient()
    vi.mocked(client.post).mockRejectedValue({ code: 'RESERVATION_CONFLICT', message: 'x' })
    render(<ReservationsPage circleId="k1" client={client} />)
    await screen.findByRole('button', { name: '予約する' }) // 車を読み込むとフォームが出る

    await userEvent.type(screen.getByLabelText('開始'), '2026-12-16T10:00')
    await userEvent.type(screen.getByLabelText('終了'), '2026-12-16T12:00')
    await userEvent.click(screen.getByRole('button', { name: '予約する' }))

    expect(await screen.findByRole('alert')).toHaveTextContent('すでに')
  })

  it('時間帯が重なって予約できなかったとき、そのままキャンセル待ちを申請でき、申請できたことを表示する', async () => {
    const client = fakeClient()
    vi.mocked(client.post).mockImplementation(async (path: string) => {
      if (path.endsWith('/reservations')) return Promise.reject({ code: 'RESERVATION_CONFLICT', message: 'x' })
      return {}
    })
    render(<ReservationsPage circleId="k1" client={client} />)
    await screen.findByRole('button', { name: '予約する' }) // 車を読み込むとフォームが出る

    await userEvent.type(screen.getByLabelText('開始'), '2026-12-16T10:00')
    await userEvent.type(screen.getByLabelText('終了'), '2026-12-16T12:00')
    await userEvent.click(screen.getByRole('button', { name: '予約する' }))
    await userEvent.click(await screen.findByRole('button', { name: 'キャンセル待ちを申請' }))

    await waitFor(() =>
      expect(client.post).toHaveBeenCalledWith('/cars/c1/waitlist', {
        start: new Date(2026, 11, 16, 10).toISOString(),
        end: new Date(2026, 11, 16, 12).toISOString(),
      }),
    )
    await waitFor(() => expect(screen.getByRole('alert')).toHaveTextContent('キャンセル待ちを申請しました'))
  })

  it('重なり以外の理由で予約できなかったときは、キャンセル待ちの申請ボタンは出ない', async () => {
    const client = fakeClient()
    vi.mocked(client.post).mockRejectedValue({ code: 'PAST_PERIOD', message: 'x' })
    render(<ReservationsPage circleId="k1" client={client} />)
    await screen.findByRole('button', { name: '予約する' }) // 車を読み込むとフォームが出る

    await userEvent.type(screen.getByLabelText('開始'), '2026-12-16T10:00')
    await userEvent.type(screen.getByLabelText('終了'), '2026-12-16T12:00')
    await userEvent.click(screen.getByRole('button', { name: '予約する' }))

    await screen.findByRole('alert')
    expect(screen.queryByRole('button', { name: 'キャンセル待ちを申請' })).not.toBeInTheDocument()
  })

  it('自分の予約を一覧し、「利用開始」を押すと開始してカレンダーも取り直す', async () => {
    const client = fakeClient([existing], [existing])
    render(<ReservationsPage circleId="k1" client={client} />)
    const start = await screen.findByRole('button', { name: '利用開始' })
    const before = vi.mocked(client.get).mock.calls.length

    await userEvent.click(start)

    await waitFor(() => expect(client.post).toHaveBeenCalledWith('/reservations/r1/start'))
    await waitFor(() => expect(vi.mocked(client.get).mock.calls.length).toBeGreaterThan(before))
  })

  it('自分の予約の日時を変更すると、新しい日時を送ってカレンダーも取り直す', async () => {
    const client = fakeClient([existing], [existing])
    render(<ReservationsPage circleId="k1" client={client} />)
    await userEvent.click(await screen.findByRole('button', { name: '日時を変更' }))
    const before = vi.mocked(client.get).mock.calls.length

    await userEvent.click(screen.getByRole('button', { name: '変更を確定する' }))

    await waitFor(() => expect(client.post).toHaveBeenCalledWith('/reservations/r1/reschedule', expect.any(Object)))
    await waitFor(() => expect(vi.mocked(client.get).mock.calls.length).toBeGreaterThan(before))
  })

  it('自分の予約をキャンセルできなかったときは、その理由を表示する', async () => {
    const client = fakeClient([existing], [existing])
    vi.mocked(client.post).mockRejectedValue({ code: 'INVALID_STATUS', message: 'x' })
    render(<ReservationsPage circleId="k1" client={client} />)

    await userEvent.click(await screen.findByRole('button', { name: 'キャンセル' }))

    expect(await screen.findByRole('alert')).toHaveTextContent('今の状態では')
  })

  it('自分のキャンセル待ちを一覧し、「取り消す」を押すと取り下げて取り直す', async () => {
    const entry = {
      id: 'w1', carId: 'c1', circleId: 'k1', memberId: 'me', status: 'waiting',
      start: existing.start, end: existing.end, createdAt: existing.start,
    }
    const client = fakeClient([existing], [], [entry])
    render(<ReservationsPage circleId="k1" client={client} />)
    const withdraw = await screen.findByRole('button', { name: '取り消す' })
    const before = vi.mocked(client.get).mock.calls.length

    await userEvent.click(withdraw)

    await waitFor(() => expect(client.post).toHaveBeenCalledWith('/waitlist/w1/withdraw'))
    await waitFor(() => expect(vi.mocked(client.get).mock.calls.length).toBeGreaterThan(before))
  })

  it('読み込みに失敗したときは、エラーを表示する', async () => {
    const client: CarHttpClient = { get: vi.fn().mockRejectedValue(new Error('x')), post: vi.fn() }
    render(<ReservationsPage circleId="k1" client={client} />)

    expect(await screen.findByRole('alert')).toHaveTextContent('読み込めませんでした')
  })
})
