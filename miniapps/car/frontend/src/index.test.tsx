import { render, screen } from '@testing-library/react'
import { describe, expect, it } from 'vitest'

import { manifest, Panel } from './index'

// 本体(user アプリ)から見える入口は、manifest と Panel だけ。
// 本体は、この2つを registry に1か所だけ登録する(registry は #5)。
describe('車の予約ミニアプリの入口', () => {
  it('manifest は、registry に登録するための id と名前を持つ', () => {
    expect(manifest.id).toBe('car')
    expect(manifest.name).toBe('車の予約')
  })

  it('Panel は、本体から渡される circleId と HTTP クライアントだけで描画できる', async () => {
    const client = {
      get: async (path: string) => (path.endsWith('/cars') ? { cars: [] } : { reservations: [], waitlist: [] }),
      post: async () => ({}),
    }
    render(<Panel circleId="k1" client={client} />)
    expect(screen.getByRole('heading', { name: '車の予約' })).toBeInTheDocument()
    expect(await screen.findByText('このサークルには、まだ車が登録されていません')).toBeInTheDocument()
  })
})
