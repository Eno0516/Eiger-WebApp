import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, it, expect, vi } from 'vitest'
import { CircleApplyForm } from './CircleApplyForm'

describe('CircleApplyForm', () => {
  it('本名と学籍番号を入力して送信すると、入力値が onSubmit に渡る', async () => {
    const onSubmit = vi.fn()
    render(<CircleApplyForm isSubmitting={false} onSubmit={onSubmit} />)
    await userEvent.type(screen.getByLabelText('本名'), '阪大太郎')
    await userEvent.type(screen.getByLabelText('学籍番号'), '09A12345')

    await userEvent.click(screen.getByRole('button', { name: '申請する' }))

    expect(onSubmit).toHaveBeenCalledWith({ realName: '阪大太郎', studentId: '09A12345' })
  })

  it('未入力のままだと送信できず onSubmit を呼ばない', async () => {
    const onSubmit = vi.fn()
    render(<CircleApplyForm isSubmitting={false} onSubmit={onSubmit} />)

    await userEvent.click(screen.getByRole('button', { name: '申請する' }))

    expect(onSubmit).not.toHaveBeenCalled()
  })

  it('送信中はボタンを押せず、表示が「送信中...」になる', () => {
    render(<CircleApplyForm isSubmitting onSubmit={vi.fn()} />)

    const button = screen.getByRole('button', { name: '送信中...' }) as HTMLButtonElement
    expect(button.disabled).toBe(true)
  })
})
