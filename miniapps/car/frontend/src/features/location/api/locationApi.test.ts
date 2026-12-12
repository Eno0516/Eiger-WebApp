import { describe, expect, it, vi } from 'vitest'

import type { CarHttpClient } from '../../reservation'
import { createLocationApi } from './locationApi'

const fakeClient = (): CarHttpClient => ({
  get: vi.fn().mockResolvedValue({}),
  post: vi.fn().mockResolvedValue({}),
})

describe('createLocationApi', () => {
  it('車の最新の申告を取得する', async () => {
    const client = fakeClient()
    vi.mocked(client.get).mockResolvedValue({ carId: 'c1', link: 'https://maps.app.goo.gl/x' })

    const report = await createLocationApi(client).getLatest('c1')

    expect(client.get).toHaveBeenCalledWith('/cars/c1/location')
    expect(report).toMatchObject({ carId: 'c1' })
  })

  it('まだ申告がない車（NOT_FOUND）は null を返す', async () => {
    const client = fakeClient()
    vi.mocked(client.get).mockRejectedValue({ code: 'NOT_FOUND', message: 'x' })

    expect(await createLocationApi(client).getLatest('c1')).toBeNull()
  })

  it('NOT_FOUND 以外の失敗は、そのまま投げる', async () => {
    const client = fakeClient()
    vi.mocked(client.get).mockRejectedValue({ code: 'INTERNAL', message: 'x' })

    await expect(createLocationApi(client).getLatest('c1')).rejects.toMatchObject({ code: 'INTERNAL' })
  })

  it('位置の申告は、予約に対してリンクとメモを送る', async () => {
    const client = fakeClient()

    await createLocationApi(client).report('r1', { link: 'https://maps.app.goo.gl/x', note: '2階' })

    expect(client.post).toHaveBeenCalledWith('/reservations/r1/location', {
      link: 'https://maps.app.goo.gl/x',
      note: '2階',
    })
  })
})
