import { render, screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'

import type { EventHttpClient } from '../../features/event'
import { EventsPage } from './index'

const events = [{ id: 'e1', title: '新歓BBQ', date: '2026-12-24', description: 'みんなで焼肉' }]
const defaults = [{ label: '一言コメント', kind: 'text', options: [], required: false }]

function fakeClient(): EventHttpClient {
  return {
    get: vi.fn(async (path: string) => (path.endsWith('/default-questions') ? { questions: defaults } : { events })),
    post: vi.fn().mockResolvedValue({}),
    put: vi.fn().mockResolvedValue({}),
  }
}

describe('EventsPage', () => {
  it('サークルのイベントの一覧が表示される', async () => {
    render(<EventsPage circleId="k1" client={fakeClient()} isAdmin={false} />)

    expect(await screen.findByText(/新歓BBQ/)).toBeInTheDocument()
  })

  it('管理者でないメンバーには、作成フォームと質問の設定を出さず、標準の質問も取得しない', async () => {
    const client = fakeClient()
    render(<EventsPage circleId="k1" client={client} isAdmin={false} />)
    await screen.findByText(/新歓BBQ/)

    expect(screen.queryByRole('button', { name: '作成する' })).not.toBeInTheDocument()
    expect(screen.queryByRole('button', { name: '保存する' })).not.toBeInTheDocument()
    expect(client.get).not.toHaveBeenCalledWith('/circles/k1/default-questions')
  })

  it('管理者が作成フォームに入力して送ると、その内容がサーバーに送られ、一覧が取り直される', async () => {
    const client = fakeClient()
    render(<EventsPage circleId="k1" client={client} isAdmin={true} />)
    await screen.findByText(/新歓BBQ/)

    await userEvent.type(screen.getByLabelText('タイトル'), '忘年会')
    await userEvent.type(screen.getByLabelText('開催日'), '2026-12-28')
    await userEvent.click(screen.getByRole('button', { name: '作成する' }))

    await waitFor(() =>
      expect(client.post).toHaveBeenCalledWith('/circles/k1/events', {
        title: '忘年会', date: '2026-12-28', description: '', participantNotes: '', lineGroupUrl: null,
      }),
    )
    await waitFor(() => expect(vi.mocked(client.get).mock.calls.filter(([p]) => p === '/circles/k1/events')).toHaveLength(2))
  })

  it('作成に失敗したら、理由が表示される', async () => {
    const client = fakeClient()
    vi.mocked(client.post).mockRejectedValue({ code: 'INVALID_LINE_GROUP_URL' })
    render(<EventsPage circleId="k1" client={client} isAdmin={true} />)
    await screen.findByText(/新歓BBQ/)

    await userEvent.type(screen.getByLabelText('タイトル'), '忘年会')
    await userEvent.type(screen.getByLabelText('開催日'), '2026-12-28')
    await userEvent.click(screen.getByRole('button', { name: '作成する' }))

    expect(await screen.findByText('LINE グループの URL は、https:// から始まる URL を入力してください')).toBeInTheDocument()
  })

  it('管理者は、標準の質問を設定済みの内容から編集して保存できる', async () => {
    const client = fakeClient()
    render(<EventsPage circleId="k1" client={client} isAdmin={true} />)

    expect(await screen.findByDisplayValue('一言コメント')).toBeInTheDocument()
    await userEvent.click(screen.getByLabelText('必須'))
    await userEvent.click(screen.getByRole('button', { name: '保存する' }))

    await waitFor(() =>
      expect(client.put).toHaveBeenCalledWith('/circles/k1/default-questions', {
        questions: [{ label: '一言コメント', kind: 'text', options: [], required: true }],
      }),
    )
    expect(await screen.findByText('保存しました')).toBeInTheDocument()
  })

  it('一覧を読み込めなかったら、その旨が表示される', async () => {
    const client = fakeClient()
    vi.mocked(client.get).mockRejectedValue(new Error('x'))
    render(<EventsPage circleId="k1" client={client} isAdmin={false} />)

    expect(await screen.findByText(/イベントを読み込めませんでした/)).toBeInTheDocument()
  })
})
