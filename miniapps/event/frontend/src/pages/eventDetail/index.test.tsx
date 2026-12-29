import { render, screen, waitFor, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'

import type { EventHttpClient } from '../../features/event'
import { EventDetailPage } from './index'

const questions = [
  { id: 'q1', label: '一言コメント', kind: 'text', options: [], required: false },
  { id: 'q2', label: 'レンタルの有無', kind: 'single_select', options: ['あり', 'なし'], required: true },
  { id: 'q3', label: '食べ物', kind: 'multi_select', options: ['肉', '野菜'], required: false },
]
const base = { id: 'e1', confirmed: false, title: '新歓BBQ', date: '2026-12-24', description: 'みんなで焼肉', questions, myAnswers: {}, participant: null }
const participant = { notes: '13時に駅前集合', lineGroupUrl: 'https://line.me/ti/g/abc', participants: ['はなこ', 'たろう'] }

const notApplied = { ...base, state: 'not_applied' }
const applied = { ...base, state: 'applied', myAnswers: { q2: ['あり'] } }
const confirmed = { ...base, state: 'confirmed', myAnswers: { q2: ['あり'] }, participant }
const rejected = { ...base, state: 'rejected', questions: [], participant: null }

function clientReturning(view: unknown): EventHttpClient {
  return { get: vi.fn().mockResolvedValue(view), post: vi.fn().mockResolvedValue({}), put: vi.fn().mockResolvedValue({}) }
}

const SECRETS = ['13時に駅前集合', 'https://line.me/ti/g/abc', 'たろう']

describe('EventDetailPage: 状態別の表示', () => {
  it('未申込: 告知と質問のフォームが見え、参加者限定の内容は見えない', async () => {
    render(<EventDetailPage eventId="e1" client={clientReturning(notApplied)} />)

    expect(await screen.findByRole('heading', { name: '新歓BBQ' })).toBeInTheDocument()
    expect(screen.getByText('2026/12/24')).toBeInTheDocument()
    expect(screen.getByText('みんなで焼肉')).toBeInTheDocument()
    expect(screen.getByRole('button', { name: '参加希望' })).toBeInTheDocument()
    for (const s of SECRETS) expect(screen.queryByText(s)).not.toBeInTheDocument()
  })

  it('申請中: 「申請済み」と表示され、自分の回答が入ったフォームで修正できる。参加者限定の内容は見えない', async () => {
    render(<EventDetailPage eventId="e1" client={clientReturning(applied)} />)

    expect(await screen.findByText('申請済み')).toBeInTheDocument()
    expect(screen.getByLabelText('あり')).toBeChecked()
    expect(screen.getByRole('button', { name: '回答を修正する' })).toBeInTheDocument()
    expect(screen.queryByRole('button', { name: '参加希望' })).not.toBeInTheDocument()
    for (const s of SECRETS) expect(screen.queryByText(s)).not.toBeInTheDocument()
  })

  it('参加可: 参加者向けの案内・LINE グループの URL・参加者のあだ名が見える', async () => {
    render(<EventDetailPage eventId="e1" client={clientReturning(confirmed)} />)

    expect(await screen.findByText('参加可')).toBeInTheDocument()
    expect(screen.getByText('13時に駅前集合')).toBeInTheDocument()
    expect(screen.getByRole('link', { name: 'LINE グループに参加する' })).toHaveAttribute('href', 'https://line.me/ti/g/abc')
    const list = screen.getByRole('list', { name: '参加者' })
    expect(within(list).getAllByRole('listitem').map((li) => li.textContent)).toEqual(['はなこ', 'たろう'])
  })

  it('参加可で LINE グループの URL が無いときは、リンクを出さない', async () => {
    render(<EventDetailPage eventId="e1" client={clientReturning({ ...confirmed, participant: { ...participant, lineGroupUrl: null } })} />)

    expect(await screen.findByText('13時に駅前集合')).toBeInTheDocument()
    expect(screen.queryByRole('link', { name: 'LINE グループに参加する' })).not.toBeInTheDocument()
  })

  it('見送り: 結果だけが見え、質問のフォームも参加者限定の内容も見えない', async () => {
    render(<EventDetailPage eventId="e1" client={clientReturning(rejected)} />)

    expect(await screen.findByText('今回は見送りとなりました')).toBeInTheDocument()
    expect(screen.queryByRole('button')).not.toBeInTheDocument()
    for (const s of SECRETS) expect(screen.queryByText(s)).not.toBeInTheDocument()
  })

  it('参加可でない状態で、サーバーが参加者限定の内容を誤って返しても、画面には出さない', async () => {
    render(<EventDetailPage eventId="e1" client={clientReturning({ ...applied, participant })} />)

    await screen.findByText('申請済み')
    for (const s of SECRETS) expect(screen.queryByText(s)).not.toBeInTheDocument()
  })
})

describe('EventDetailPage: 申込', () => {
  // サーバーを模す: 申込を受けると、以降は申請中の内容を返す。
  function statefulClient(): EventHttpClient {
    let current: unknown = notApplied
    return {
      get: vi.fn(async () => current),
      post: vi.fn(async () => {
        current = applied
        return {}
      }),
      put: vi.fn().mockResolvedValue({}),
    }
  }

  it('回答して「参加希望」を押すと、回答が送られ、表示が申請済みに変わる', async () => {
    const client = statefulClient()
    render(<EventDetailPage eventId="e1" client={client} />)
    await screen.findByRole('button', { name: '参加希望' })

    await userEvent.type(screen.getByLabelText('一言コメント'), 'よろしく')
    await userEvent.click(screen.getByLabelText('あり'))
    await userEvent.click(screen.getByLabelText('肉'))
    await userEvent.click(screen.getByLabelText('野菜'))
    await userEvent.click(screen.getByRole('button', { name: '参加希望' }))

    await waitFor(() =>
      expect(client.post).toHaveBeenCalledWith('/events/e1/application', {
        answers: { q1: ['よろしく'], q2: ['あり'], q3: ['肉', '野菜'] },
      }),
    )
    expect(await screen.findByText('申請済み')).toBeInTheDocument()
    expect(screen.queryByRole('button', { name: '参加希望' })).not.toBeInTheDocument()
  })

  it('必須の質問に答えていないと送らず、その旨を表示する', async () => {
    const client = statefulClient()
    render(<EventDetailPage eventId="e1" client={client} />)
    await screen.findByRole('button', { name: '参加希望' })

    await userEvent.click(screen.getByRole('button', { name: '参加希望' }))

    expect(client.post).not.toHaveBeenCalled()
    expect(screen.getByText('必須の質問に答えてください')).toBeInTheDocument()
  })

  it('申込に失敗したら、理由を表示し、状態は変わらない', async () => {
    const client = statefulClient()
    vi.mocked(client.post).mockRejectedValue({ code: 'ALREADY_APPLIED' })
    render(<EventDetailPage eventId="e1" client={client} />)
    await screen.findByRole('button', { name: '参加希望' })

    await userEvent.click(screen.getByLabelText('あり'))
    await userEvent.click(screen.getByRole('button', { name: '参加希望' }))

    expect(await screen.findByText('すでに参加を申し込んでいます')).toBeInTheDocument()
    expect(screen.getByRole('button', { name: '参加希望' })).toBeInTheDocument()
  })

  it('申請中に回答を修正すると、修正した回答が送られる', async () => {
    const client = clientReturning(applied)
    render(<EventDetailPage eventId="e1" client={client} />)
    await screen.findByText('申請済み')

    await userEvent.click(screen.getByLabelText('なし'))
    await userEvent.click(screen.getByRole('button', { name: '回答を修正する' }))

    await waitFor(() => expect(client.put).toHaveBeenCalledWith('/events/e1/application', { answers: { q2: ['なし'] } }))
    expect(await screen.findByText('回答を修正しました')).toBeInTheDocument()
  })
})

describe('EventDetailPage: 見られないとき', () => {
  function failing(code: string): EventHttpClient {
    return { get: vi.fn().mockRejectedValue({ code }), post: vi.fn(), put: vi.fn() }
  }

  it('サークルのメンバーでない人には、参加申請が承認されると見られることを案内する(内容は出さない)', async () => {
    render(<EventDetailPage eventId="e1" client={failing('NOT_MEMBER')} />)

    expect(await screen.findByText(/サークルのメンバーだけが見られます/)).toBeInTheDocument()
    expect(screen.getByRole('link', { name: 'ホームへ' })).toHaveAttribute('href', '/')
    expect(screen.queryByRole('heading', { name: '新歓BBQ' })).not.toBeInTheDocument()
  })

  it('存在しないイベントは、見つからないと表示する', async () => {
    render(<EventDetailPage eventId="e1" client={failing('NOT_FOUND')} />)

    expect(await screen.findByText('イベントが見つかりません')).toBeInTheDocument()
  })

  it('それ以外の失敗は、読み込めなかったと表示する', async () => {
    render(<EventDetailPage eventId="e1" client={failing('WHAT')} />)

    expect(await screen.findByText(/イベントを読み込めませんでした/)).toBeInTheDocument()
  })
})

describe('EventDetailPage: 確定後', () => {
  it('未申込: 申込は締め切られたと表示され、申込のフォームは出ない', async () => {
    render(<EventDetailPage eventId="e1" client={clientReturning({ ...notApplied, confirmed: true })} />)

    expect(await screen.findByText(/このイベントは確定しました/)).toBeInTheDocument()
    expect(screen.queryByRole('button', { name: '参加希望' })).not.toBeInTheDocument()
  })

  it('申請中: 申請済みの表示は残り、回答の修正フォームは出ない', async () => {
    render(<EventDetailPage eventId="e1" client={clientReturning({ ...applied, confirmed: true })} />)

    expect(await screen.findByText('申請済み')).toBeInTheDocument()
    expect(screen.getByText(/このイベントは確定しました/)).toBeInTheDocument()
    expect(screen.queryByRole('button', { name: '回答を修正する' })).not.toBeInTheDocument()
  })

  it('参加可: 参加者向けの内容は見え続け、回答の修正フォームは出ない', async () => {
    render(<EventDetailPage eventId="e1" client={clientReturning({ ...confirmed, confirmed: true })} />)

    expect(await screen.findByText('13時に駅前集合')).toBeInTheDocument()
    expect(screen.queryByRole('button', { name: '回答を修正する' })).not.toBeInTheDocument()
  })

  it('確定前は、確定したという案内は出ない', async () => {
    render(<EventDetailPage eventId="e1" client={clientReturning(notApplied)} />)

    await screen.findByRole('button', { name: '参加希望' })
    expect(screen.queryByText(/このイベントは確定しました/)).not.toBeInTheDocument()
  })
})
