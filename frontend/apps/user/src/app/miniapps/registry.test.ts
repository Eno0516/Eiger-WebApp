import { describe, expect, it } from 'vitest'

import { findMiniapp, launcherApps } from './registry'

describe('ミニアプリの registry', () => {
  it('車の予約が登録されていて、id から引ける', () => {
    expect(findMiniapp('car')?.manifest.name).toBe('車の予約')
  })

  it('イベントが登録されていて、id から引ける', () => {
    expect(findMiniapp('event')?.manifest.name).toBe('イベント')
  })

  it('登録されていない id は引けない', () => {
    expect(findMiniapp('unknown')).toBeUndefined()
  })

  it('ランチャーには、登録済みは開ける状態で、未登録の予定のアプリは準備中で並ぶ', () => {
    const apps = launcherApps()

    expect(apps.find((a) => a.id === 'car')).toMatchObject({ name: '車の予約', available: true })
    expect(apps.find((a) => a.id === 'schedule')).toMatchObject({ available: false })
  })

  it('同じ id のアプリは 1 つだけ並ぶ（登録済みの車が準備中と重複しない）', () => {
    const ids = launcherApps().map((a) => a.id)

    expect(new Set(ids).size).toBe(ids.length)
  })
})
