import { describe, expect, it, vi } from 'vitest'

import type { EventHttpClient } from '../types'
import { createEventApi, errorMessage } from './eventApi'

function fakeClient(): EventHttpClient {
  return {
    get: vi.fn().mockResolvedValue({}),
    post: vi.fn().mockResolvedValue({}),
    put: vi.fn().mockResolvedValue({}),
  }
}

describe('eventApi', () => {
  it('イベントの一覧は、サークルの events から取得する', async () => {
    const client = fakeClient()
    vi.mocked(client.get).mockResolvedValue({ events: [{ id: 'e1', title: '新歓', date: '2026-12-24', description: '' }] })

    const events = await createEventApi(client).listEvents('k1')

    expect(client.get).toHaveBeenCalledWith('/circles/k1/events')
    expect(events).toEqual([{ id: 'e1', title: '新歓', date: '2026-12-24', description: '' }])
  })

  it('作成では、入力をそのまま送る', async () => {
    const client = fakeClient()
    await createEventApi(client).createEvent('k1', {
      title: '新歓', date: '2026-12-24', description: '焼肉', participantNotes: '駅前', lineGroupUrl: 'https://line.me/x',
    })

    expect(client.post).toHaveBeenCalledWith('/circles/k1/events', {
      title: '新歓', date: '2026-12-24', description: '焼肉', participantNotes: '駅前', lineGroupUrl: 'https://line.me/x',
    })
  })

  it('LINE グループの URL が空のときは、null を送る(設定しない)', async () => {
    const client = fakeClient()
    await createEventApi(client).createEvent('k1', {
      title: '新歓', date: '2026-12-24', description: '', participantNotes: '', lineGroupUrl: '   ',
    })

    expect(client.post).toHaveBeenCalledWith('/circles/k1/events', expect.objectContaining({ lineGroupUrl: null }))
  })

  it('標準の質問を、取得と置き換えができる', async () => {
    const client = fakeClient()
    const drafts = [{ label: '一言', kind: 'text' as const, options: [], required: false }]
    vi.mocked(client.get).mockResolvedValue({ questions: drafts })
    const api = createEventApi(client)

    expect(await api.getDefaultQuestions('k1')).toEqual(drafts)
    await api.setDefaultQuestions('k1', drafts)

    expect(client.get).toHaveBeenCalledWith('/circles/k1/default-questions')
    expect(client.put).toHaveBeenCalledWith('/circles/k1/default-questions', { questions: drafts })
  })
})

describe('errorMessage', () => {
  it('エラーコードに対応する文言を返す', () => {
    expect(errorMessage({ code: 'NOT_ADMIN' })).toBe('このサークルの管理者だけが操作できます')
    expect(errorMessage({ code: 'TITLE_REQUIRED' })).toBe('タイトルを入力してください')
  })

  it('未知のエラーは、汎用の文言にする(内部の情報を出さない)', () => {
    expect(errorMessage(new Error('secret'))).toBe('操作に失敗しました。もう一度お試しください。')
    expect(errorMessage({ code: 'WHAT' })).toBe('操作に失敗しました。もう一度お試しください。')
  })
})
