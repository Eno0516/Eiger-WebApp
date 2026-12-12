import { render, screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'

import type { CarHttpClient } from '../../features/reservation'
import { LocationsPage } from './index'

const cars = [{ id: 'c1', circleId: 'k1', name: 'プリウス', plateNumber: 'a', available: true }]
const inUse = {
  id: 'r1', carId: 'c1', circleId: 'k1', memberId: 'm1', status: 'in_use',
  start: new Date(2026, 11, 16, 9).toISOString(), end: new Date(2026, 11, 16, 11).toISOString(),
}
const report = {
  carId: 'c1', reservationId: 'r0', memberId: 'm2',
  link: 'https://maps.app.goo.gl/x', note: '2階の端', reportedAt: new Date(2026, 11, 15, 18).toISOString(),
}

function fakeClient(opts: { mine?: unknown[]; location?: unknown } = {}): CarHttpClient {
  return {
    get: vi.fn(async (path: string) => {
      if (path.endsWith('/cars')) return { cars }
      if (path.endsWith('/mine')) return { reservations: opts.mine ?? [] }
      if (opts.location) return opts.location
      throw { code: 'NOT_FOUND', message: 'x' }
    }),
    post: vi.fn().mockResolvedValue({}),
  }
}

describe('LocationsPage', () => {
  it('車の最新の申告を、地図のリンク付きで表示する', async () => {
    render(<LocationsPage circleId="k1" client={fakeClient({ location: report })} />)

    expect(await screen.findByText('2階の端')).toBeInTheDocument()
    expect(screen.getByRole('link', { name: '地図を開く' })).toHaveAttribute('href', report.link)
  })

  it('申告がない車でも、エラーにせず「申告はありません」と表示する', async () => {
    render(<LocationsPage circleId="k1" client={fakeClient()} />)

    expect(await screen.findByText('申告はありません')).toBeInTheDocument()
    expect(screen.queryByRole('alert')).not.toBeInTheDocument()
  })

  it('利用中の予約がなければ、位置の申告フォームは出さない', async () => {
    render(<LocationsPage circleId="k1" client={fakeClient()} />)
    await screen.findByText('申告はありません')

    expect(screen.queryByRole('button', { name: '位置を共有する' })).not.toBeInTheDocument()
  })

  it('利用中の車の位置を申告すると、送信して表示を取り直す', async () => {
    const client = fakeClient({ mine: [inUse] })
    render(<LocationsPage circleId="k1" client={client} />)
    await userEvent.type(await screen.findByLabelText('Google マップのリンク'), 'https://maps.app.goo.gl/y')
    const before = vi.mocked(client.get).mock.calls.length

    await userEvent.click(screen.getByRole('button', { name: '位置を共有する' }))

    await waitFor(() =>
      expect(client.post).toHaveBeenCalledWith('/reservations/r1/location', {
        link: 'https://maps.app.goo.gl/y', note: '',
      }),
    )
    await waitFor(() => expect(vi.mocked(client.get).mock.calls.length).toBeGreaterThan(before))
  })

  it('許可されないリンクで申告できなかったときは、その理由を表示する', async () => {
    const client = fakeClient({ mine: [inUse] })
    vi.mocked(client.post).mockRejectedValue({ code: 'INVALID_LOCATION_LINK', message: 'x' })
    render(<LocationsPage circleId="k1" client={client} />)
    await userEvent.type(await screen.findByLabelText('Google マップのリンク'), 'https://example.com')

    await userEvent.click(screen.getByRole('button', { name: '位置を共有する' }))

    expect(await screen.findByRole('alert')).toHaveTextContent('地図のリンク')
  })

  it('読み込みに失敗したときは、エラーを表示する', async () => {
    const client: CarHttpClient = { get: vi.fn().mockRejectedValue(new Error('x')), post: vi.fn() }
    render(<LocationsPage circleId="k1" client={client} />)

    expect(await screen.findByRole('alert')).toHaveTextContent('読み込めませんでした')
  })
})
