import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, it, expect, vi } from 'vitest'
import { SignUpForm } from './SignUpForm'

async function fillAll(displayName: string) {
  await userEvent.type(screen.getByLabelText(/部内あだ名/), displayName)
  await userEvent.type(screen.getByLabelText('大学'), '大阪大学')
  await userEvent.type(screen.getByLabelText('学部'), '工学部')
  await userEvent.selectOptions(screen.getByLabelText('学年'), 'M1')
}

describe('SignUpForm', () => {
  it('あだ名の入力欄の下に、本名を入れずあだ名を入れる旨の説明を表示する', () => {
    render(<SignUpForm isSubmitting={false} onSubmit={vi.fn()} />)

    expect(screen.getByText('本名は入れず、あだ名を入れてください（ひらがな6文字以内）')).toBeTruthy()
  })

  it('学年は B1〜B4・M1・M2・D・OB・OG の選択式', () => {
    render(<SignUpForm isSubmitting={false} onSubmit={vi.fn()} />)

    const values = Array.from(screen.getByLabelText('学年').querySelectorAll('option'))
      .map((o) => o.getAttribute('value'))
      .filter(Boolean)
    expect(values).toEqual(['B1', 'B2', 'B3', 'B4', 'M1', 'M2', 'D', 'OB', 'OG'])
  })

  it('全項目を入力して送信すると、入力値（学年は文字列）が onSubmit に渡る', async () => {
    const onSubmit = vi.fn()
    render(<SignUpForm isSubmitting={false} onSubmit={onSubmit} />)
    await fillAll('たろう')

    await userEvent.click(screen.getByRole('button', { name: '登録する' }))

    expect(onSubmit).toHaveBeenCalledWith({
      displayName: 'たろう',
      university: '大阪大学',
      faculty: '工学部',
      grade: 'M1',
    })
  })

  it('あだ名がひらがな以外だと、送信できず onSubmit を呼ばない', async () => {
    const onSubmit = vi.fn()
    render(<SignUpForm isSubmitting={false} onSubmit={onSubmit} />)
    await fillAll('山田')

    await userEvent.click(screen.getByRole('button', { name: '登録する' }))

    expect(onSubmit).not.toHaveBeenCalled()
  })

  it('あだ名は 6 文字までしか入力できない', async () => {
    render(<SignUpForm isSubmitting={false} onSubmit={vi.fn()} />)
    const input = screen.getByLabelText(/部内あだ名/) as HTMLInputElement

    await userEvent.type(input, 'あいうえおかき')

    expect(input.value).toBe('あいうえおか')
  })
})
