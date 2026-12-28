import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'

import { EventForm } from './EventForm'

describe('EventForm', () => {
  it('入力した内容で onSubmit が呼ばれる', async () => {
    const onSubmit = vi.fn()
    render(<EventForm isSubmitting={false} onSubmit={onSubmit} />)

    await userEvent.type(screen.getByLabelText('タイトル'), '新歓BBQ')
    await userEvent.type(screen.getByLabelText('開催日'), '2026-12-24')
    await userEvent.type(screen.getByLabelText('告知'), 'みんなで焼肉')
    await userEvent.type(screen.getByLabelText('参加者向けの案内'), '13時に駅前集合')
    await userEvent.type(screen.getByLabelText('LINE グループの URL'), 'https://line.me/ti/g/abc')
    await userEvent.click(screen.getByRole('button', { name: '作成する' }))

    expect(onSubmit).toHaveBeenCalledWith({
      title: '新歓BBQ',
      date: '2026-12-24',
      description: 'みんなで焼肉',
      participantNotes: '13時に駅前集合',
      lineGroupUrl: 'https://line.me/ti/g/abc',
    })
  })

  it('タイトルか開催日が未入力のままでは送信できない', async () => {
    const onSubmit = vi.fn()
    render(<EventForm isSubmitting={false} onSubmit={onSubmit} />)

    await userEvent.type(screen.getByLabelText('タイトル'), '新歓BBQ')
    await userEvent.click(screen.getByRole('button', { name: '作成する' }))

    expect(onSubmit).not.toHaveBeenCalled()
    expect(screen.getByText('タイトルと開催日を入力してください')).toBeInTheDocument()
  })

  it('送信中はボタンを押せない。サーバーのエラーは表示される', () => {
    render(<EventForm isSubmitting={true} error="タイトルを入力してください" onSubmit={vi.fn()} />)

    expect(screen.getByRole('button', { name: '作成する' })).toBeDisabled()
    expect(screen.getByRole('alert')).toHaveTextContent('タイトルを入力してください')
  })
})
