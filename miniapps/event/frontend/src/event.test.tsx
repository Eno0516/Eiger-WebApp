import { render, screen } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'

import { manifest, Panel } from './index'

// 本体(user アプリ)から見える入口は、manifest と Panel だけ。本体は、この 2 つを registry に 1 か所だけ登録する。
describe('イベントのミニアプリの入口', () => {
  it('manifest は、registry に登録するための id と名前を持つ', () => {
    expect(manifest.id).toBe('event')
    expect(manifest.name).toBe('イベント')
  })

  it('Panel は、本体から渡される circleId と HTTP クライアントだけで描画できる', async () => {
    const client = { get: vi.fn().mockResolvedValue({ events: [] }), post: vi.fn(), put: vi.fn() }
    render(<Panel circleId="k1" client={client} />)

    expect(screen.getByRole('heading', { name: 'イベント' })).toBeInTheDocument()
    expect(await screen.findByText('まだイベントがありません')).toBeInTheDocument()
  })
})
