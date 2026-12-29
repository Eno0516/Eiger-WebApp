import { fireEvent, render, screen, waitFor, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'

import type { EventHttpClient } from '../../features/event'
import { EventManagePage } from './index'

const questions = [
  { id: 'q1', label: 'レンタルの有無', kind: 'single_select', options: ['あり', 'なし'], required: true },
  { id: 'q2', label: '一言コメント', kind: 'text', options: [], required: false },
]
const participants = [
  { userId: 'u1', nickname: 'めんばー', status: 'applied', answers: { q1: ['あり'], q2: ['よろしく'] }, appliedAt: '2026-12-01T09:00:00Z' },
  { userId: 'u2', nickname: 'つぎのひと', status: 'confirmed', answers: { q1: ['なし'] }, appliedAt: '2026-12-01T10:00:00Z' },
]

type Setup = { participants?: unknown[]; getError?: unknown; confirmed?: boolean; announcements?: unknown[]; groupLinked?: boolean }

function fakeClient({ participants: list = participants, getError, confirmed = false, announcements = [], groupLinked = true }: Setup = {}): EventHttpClient {
  return {
    get: vi.fn(async (path: string) => {
      if (getError && path.endsWith('/participants')) throw getError
      if (path === '/events/e1/announcements') return { groupLinked, announcements }
      if (path === '/events/e1') return { id: 'e1', title: '新歓BBQ', confirmed }
      return path.endsWith('/participants') ? { participants: list } : { questions }
    }),
    post: vi.fn().mockResolvedValue({}),
    put: vi.fn().mockResolvedValue({}),
  }
}

describe('EventManagePage', () => {
  describe('申込者の一覧', () => {
    it('申込者が、あだ名・状態・回答つきで表示される', async () => {
      render(<EventManagePage eventId="e1" client={fakeClient()} />)

      const row = (await screen.findByText('めんばー')).closest('li') as HTMLElement
      expect(row).toHaveTextContent('申込中')
      expect(row).toHaveTextContent('レンタルの有無: あり')
      expect(row).toHaveTextContent('一言コメント: よろしく')
      expect(screen.getByText('つぎのひと').closest('li')).toHaveTextContent('参加可')
    })

    it('申込者がいなければ、その旨が表示される', async () => {
      render(<EventManagePage eventId="e1" client={fakeClient({ participants: [] })} />)

      expect(await screen.findByText('まだ申込がありません')).toBeInTheDocument()
    })

    it('管理者でないと、申込者は見られず、その旨が表示される', async () => {
      render(<EventManagePage eventId="e1" client={fakeClient({ getError: { code: 'NOT_ADMIN' } })} />)

      expect(await screen.findByText('このサークルの管理者だけが操作できます')).toBeInTheDocument()
      expect(screen.queryByRole('button', { name: '参加可にする' })).not.toBeInTheDocument()
    })
  })

  describe('参加可・見送りの決定', () => {
    it('選んだ 1 人を参加可にすると、その人だけがサーバーに送られ、一覧が取り直される', async () => {
      const client = fakeClient()
      render(<EventManagePage eventId="e1" client={client} />)
      await userEvent.click(await screen.findByLabelText('めんばーを選ぶ'))
      await userEvent.click(screen.getByRole('button', { name: '参加可にする' }))

      await waitFor(() =>
        expect(client.put).toHaveBeenCalledWith('/events/e1/participants/status', { userIds: ['u1'], status: 'confirmed' }),
      )
      await waitFor(() =>
        expect(vi.mocked(client.get).mock.calls.filter(([p]) => p === '/events/e1/participants')).toHaveLength(2),
      )
    })

    it('複数人を選んで、一度に見送りにできる', async () => {
      const client = fakeClient()
      render(<EventManagePage eventId="e1" client={client} />)
      await userEvent.click(await screen.findByLabelText('めんばーを選ぶ'))
      await userEvent.click(screen.getByLabelText('つぎのひとを選ぶ'))
      await userEvent.click(screen.getByRole('button', { name: '見送りにする' }))

      await waitFor(() =>
        expect(client.put).toHaveBeenCalledWith('/events/e1/participants/status', { userIds: ['u1', 'u2'], status: 'rejected' }),
      )
    })

    it('「全員を選ぶ」で、申込者全員を選べる', async () => {
      const client = fakeClient()
      render(<EventManagePage eventId="e1" client={client} />)
      await userEvent.click(await screen.findByLabelText('全員を選ぶ'))
      await userEvent.click(screen.getByRole('button', { name: '参加可にする' }))

      await waitFor(() =>
        expect(client.put).toHaveBeenCalledWith('/events/e1/participants/status', { userIds: ['u1', 'u2'], status: 'confirmed' }),
      )
    })

    it('誰も選んでいないときは、決定のボタンを押せない', async () => {
      render(<EventManagePage eventId="e1" client={fakeClient()} />)
      await screen.findByText('めんばー')

      expect(screen.getByRole('button', { name: '参加可にする' })).toBeDisabled()
      expect(screen.getByRole('button', { name: '見送りにする' })).toBeDisabled()
    })

    it('決定に成功したら、選択が解除される', async () => {
      render(<EventManagePage eventId="e1" client={fakeClient()} />)
      await userEvent.click(await screen.findByLabelText('めんばーを選ぶ'))
      await userEvent.click(screen.getByRole('button', { name: '参加可にする' }))

      await waitFor(() => expect(screen.getByLabelText('めんばーを選ぶ')).not.toBeChecked())
    })

    it('決定に失敗したら理由が表示され、選択は残る(やり直せる)', async () => {
      const client = fakeClient()
      vi.mocked(client.put).mockRejectedValue({ code: 'NOT_FOUND' })
      render(<EventManagePage eventId="e1" client={client} />)
      await userEvent.click(await screen.findByLabelText('めんばーを選ぶ'))
      await userEvent.click(screen.getByRole('button', { name: '参加可にする' }))

      expect(await screen.findByText(/申込が見つかりませんでした.*誰も変更されていません/)).toBeInTheDocument()
      expect(screen.getByLabelText('めんばーを選ぶ')).toBeChecked()
    })
  })

  describe('イベントの質問', () => {
    it('申込がまだなければ、質問を編集して保存できる', async () => {
      const client = fakeClient({ participants: [] })
      render(<EventManagePage eventId="e1" client={client} />)

      expect(await screen.findByDisplayValue('レンタルの有無')).toBeInTheDocument()
      await userEvent.click(screen.getAllByLabelText('必須')[1])
      await userEvent.click(screen.getByRole('button', { name: '保存する' }))

      await waitFor(() =>
        expect(client.put).toHaveBeenCalledWith('/events/e1/questions', {
          questions: [
            { label: 'レンタルの有無', kind: 'single_select', options: ['あり', 'なし'], required: true },
            { label: '一言コメント', kind: 'text', options: [], required: true },
          ],
        }),
      )
      expect(await screen.findByText('保存しました')).toBeInTheDocument()
    })

    it('申込が入った後は、質問は変更できない旨を出し、編集フォームは出さない', async () => {
      render(<EventManagePage eventId="e1" client={fakeClient()} />)

      expect(await screen.findByText(/申込が入っているため、質問は変更できません/)).toBeInTheDocument()
      expect(screen.queryByRole('button', { name: '保存する' })).not.toBeInTheDocument()
      const list = within(screen.getByRole('list', { name: '質問' }))
      expect(list.getByText(/レンタルの有無/)).toBeInTheDocument()
    })

    it('保存時に申込が入っていたら、変更できなかった理由が表示される', async () => {
      const client = fakeClient({ participants: [] })
      vi.mocked(client.put).mockRejectedValue({ code: 'QUESTIONS_LOCKED' })
      render(<EventManagePage eventId="e1" client={client} />)
      await screen.findByDisplayValue('レンタルの有無')
      await userEvent.click(screen.getByRole('button', { name: '保存する' }))

      expect(await screen.findByText('参加申込が入ったため、質問は変更できません')).toBeInTheDocument()
    })
  })

  describe('イベントの確定', () => {
    it('「イベントを確定する」を押し、確認で「確定する」を選ぶと確定され、確定済みの表示になる', async () => {
      const client = fakeClient()
      render(<EventManagePage eventId="e1" client={client} />)
      await userEvent.click(await screen.findByRole('button', { name: 'イベントを確定する' }))
      expect(screen.getByText(/元に戻せません/)).toBeInTheDocument()
      vi.mocked(client.get).mockImplementation(async (path: string) => {
        if (path === '/events/e1') return { id: 'e1', title: '新歓BBQ', confirmed: true }
        return path.endsWith('/participants') ? { participants } : { questions }
      })
      await userEvent.click(screen.getByRole('button', { name: '確定する' }))

      await waitFor(() => expect(client.post).toHaveBeenCalledWith('/events/e1/confirmation'))
      expect(await screen.findByText('このイベントは確定しました')).toBeInTheDocument()
    })

    it('確認で「やめる」を選ぶと、確定されない', async () => {
      const client = fakeClient()
      render(<EventManagePage eventId="e1" client={client} />)
      await userEvent.click(await screen.findByRole('button', { name: 'イベントを確定する' }))
      await userEvent.click(screen.getByRole('button', { name: 'やめる' }))

      expect(client.post).not.toHaveBeenCalled()
      expect(screen.getByRole('button', { name: 'イベントを確定する' })).toBeInTheDocument()
    })

    it('確定に失敗したら、理由が表示される', async () => {
      const client = fakeClient()
      vi.mocked(client.post).mockRejectedValue({ code: 'EVENT_CONFIRMED' })
      render(<EventManagePage eventId="e1" client={client} />)
      await userEvent.click(await screen.findByRole('button', { name: 'イベントを確定する' }))
      await userEvent.click(screen.getByRole('button', { name: '確定する' }))

      expect(await screen.findByText('このイベントは確定済みのため、変更できません')).toBeInTheDocument()
    })

    it('確定済みのイベントでは、決定のボタンも質問の編集も出ず、確定メンバー(参加可の人)の一覧が出る', async () => {
      render(<EventManagePage eventId="e1" client={fakeClient({ confirmed: true })} />)

      expect(await screen.findByText('このイベントは確定しました')).toBeInTheDocument()
      expect(screen.queryByRole('button', { name: '参加可にする' })).not.toBeInTheDocument()
      expect(screen.queryByRole('button', { name: 'イベントを確定する' })).not.toBeInTheDocument()
      expect(screen.queryByRole('button', { name: '保存する' })).not.toBeInTheDocument()
      const list = screen.getByRole('list', { name: '確定メンバー' })
      expect(within(list).getAllByRole('listitem').map((li) => li.textContent)).toEqual(['つぎのひと'])
    })

    it('確定メンバーがいなければ、その旨が表示される', async () => {
      render(<EventManagePage eventId="e1" client={fakeClient({ confirmed: true, participants: [participants[0]] })} />)

      expect(await screen.findByText('確定メンバーはいません')).toBeInTheDocument()
    })
  })

  describe('LINE グループへの告知の予約', () => {
    const when = '2099-12-24T09:00'
    const iso = (local: string) => new Date(local).toISOString()
    const scheduled = { id: 'a1', eventId: 'e1', scheduledAt: '2099-12-23T00:00:00Z', status: 'scheduled', sentAt: null }
    const sent = { id: 'a2', eventId: 'e1', scheduledAt: '2026-12-01T00:00:00Z', status: 'sent', sentAt: '2026-12-01T00:00:05Z' }
    const cancelled = { id: 'a3', eventId: 'e1', scheduledAt: '2099-12-20T00:00:00Z', status: 'cancelled', sentAt: null }
    const failed = { id: 'a4', eventId: 'e1', scheduledAt: '2026-12-02T00:00:00Z', status: 'failed', sentAt: null }

    it('予約が、状態(送信待ち・送信済み・取り消し済み)つきで一覧に出る', async () => {
      render(<EventManagePage eventId="e1" client={fakeClient({ announcements: [scheduled, sent, cancelled] })} />)

      const list = await screen.findByRole('list', { name: '告知の予約' })
      const rows = within(list).getAllByRole('listitem')
      expect(rows[0]).toHaveTextContent('送信待ち')
      expect(rows[1]).toHaveTextContent('送信済み')
      expect(rows[2]).toHaveTextContent('取り消し済み')
    })

    it('送信待ちの予約にだけ、変更と取り消しの操作が出る', async () => {
      render(<EventManagePage eventId="e1" client={fakeClient({ announcements: [scheduled, sent, cancelled] })} />)

      const rows = within(await screen.findByRole('list', { name: '告知の予約' })).getAllByRole('listitem')
      expect(within(rows[0]).getByRole('button', { name: '取り消す' })).toBeInTheDocument()
      expect(within(rows[0]).getByRole('button', { name: '日時を変える' })).toBeInTheDocument()
      expect(within(rows[1]).queryByRole('button')).not.toBeInTheDocument()
      expect(within(rows[2]).queryByRole('button')).not.toBeInTheDocument()
    })

    it('日時を入れて予約すると、その日時がサーバーに送られ、一覧が取り直される', async () => {
      const client = fakeClient()
      render(<EventManagePage eventId="e1" client={client} />)
      fireEvent.change(await screen.findByLabelText('送信日時'), { target: { value: when } })
      await userEvent.click(screen.getByRole('button', { name: '予約する' }))

      await waitFor(() => expect(client.post).toHaveBeenCalledWith('/events/e1/announcements', { scheduledAt: iso(when) }))
      await waitFor(() =>
        expect(vi.mocked(client.get).mock.calls.filter(([p]) => p === '/events/e1/announcements')).toHaveLength(2),
      )
    })

    it('日時が空のままでは、予約できない', async () => {
      render(<EventManagePage eventId="e1" client={fakeClient()} />)

      expect(await screen.findByRole('button', { name: '予約する' })).toBeDisabled()
    })

    it('予約に失敗したら、理由が表示される(過去の日時など)', async () => {
      const client = fakeClient()
      vi.mocked(client.post).mockRejectedValue({ code: 'PAST_SCHEDULE' })
      render(<EventManagePage eventId="e1" client={client} />)
      fireEvent.change(await screen.findByLabelText('送信日時'), { target: { value: when } })
      await userEvent.click(screen.getByRole('button', { name: '予約する' }))

      expect(await screen.findByText('過去の日時は予約できません')).toBeInTheDocument()
    })

    it('送信待ちの予約の日時を変えられる', async () => {
      const client = fakeClient({ announcements: [scheduled] })
      render(<EventManagePage eventId="e1" client={client} />)
      await userEvent.click(await screen.findByRole('button', { name: '日時を変える' }))
      fireEvent.change(screen.getByLabelText('新しい送信日時'), { target: { value: when } })
      await userEvent.click(screen.getByRole('button', { name: '変更する' }))

      await waitFor(() => expect(client.put).toHaveBeenCalledWith('/announcements/a1', { scheduledAt: iso(when) }))
    })

    it('送信待ちの予約を取り消せる', async () => {
      const client = fakeClient({ announcements: [scheduled] })
      render(<EventManagePage eventId="e1" client={client} />)
      await userEvent.click(await screen.findByRole('button', { name: '取り消す' }))

      await waitFor(() => expect(client.post).toHaveBeenCalledWith('/announcements/a1/cancellation'))
    })

    it('取り消しに失敗したら(すでに送信済みなど)、理由が表示される', async () => {
      const client = fakeClient({ announcements: [scheduled] })
      vi.mocked(client.post).mockRejectedValue({ code: 'NOT_SCHEDULED' })
      render(<EventManagePage eventId="e1" client={client} />)
      await userEvent.click(await screen.findByRole('button', { name: '取り消す' }))

      expect(await screen.findByText('送信済み、または取り消し済みの予約は変更できません')).toBeInTheDocument()
    })


    it('決められた回数まで送信に失敗した予約は、送信失敗と表示され、操作はできない', async () => {
      render(<EventManagePage eventId="e1" client={fakeClient({ announcements: [failed] })} />)

      const row = within(await screen.findByRole('list', { name: '告知の予約' })).getByRole('listitem')
      expect(row).toHaveTextContent('送信失敗')
      expect(within(row).queryByRole('button')).not.toBeInTheDocument()
    })

    it('LINE グループが未連携なら、連携が必要な旨が出て、予約はできない', async () => {
      render(<EventManagePage eventId="e1" client={fakeClient({ groupLinked: false })} />)

      expect(await screen.findByText(/LINE グループが連携されていません/)).toBeInTheDocument()
      expect(screen.getByRole('button', { name: '予約する' })).toBeDisabled()
      expect(screen.getByLabelText('送信日時')).toBeDisabled()
    })

    it('確定済みのイベントでも、告知は予約できる', async () => {
      render(<EventManagePage eventId="e1" client={fakeClient({ confirmed: true })} />)

      expect(await screen.findByLabelText('送信日時')).toBeEnabled()
    })
  })
})
