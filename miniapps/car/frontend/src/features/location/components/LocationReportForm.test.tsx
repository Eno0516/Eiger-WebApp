import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'

import { LocationReportForm } from './LocationReportForm'

describe('LocationReportForm', () => {
  it('どの車の申告かを表示する', () => {
    render(<LocationReportForm carName="プリウス" onSubmit={vi.fn()} />)

    expect(screen.getByText('プリウス')).toBeInTheDocument()
  })

  it('リンクとメモを入力して送ると、onSubmit に渡す', async () => {
    const onSubmit = vi.fn()
    render(<LocationReportForm carName="プリウス" onSubmit={onSubmit} />)

    await userEvent.type(screen.getByLabelText('Google マップのリンク'), 'https://maps.app.goo.gl/x')
    await userEvent.type(screen.getByLabelText('メモ'), '2階')
    await userEvent.click(screen.getByRole('button', { name: '位置を共有する' }))

    expect(onSubmit).toHaveBeenCalledWith({ link: 'https://maps.app.goo.gl/x', note: '2階' })
  })

  it('リンクが空のままでは送らず、入力を促す', async () => {
    const onSubmit = vi.fn()
    render(<LocationReportForm carName="プリウス" onSubmit={onSubmit} />)

    await userEvent.click(screen.getByRole('button', { name: '位置を共有する' }))

    expect(onSubmit).not.toHaveBeenCalled()
    expect(screen.getByRole('alert')).toHaveTextContent('リンクを入力')
  })

  it('error が渡されたら表示する', () => {
    render(<LocationReportForm carName="プリウス" onSubmit={vi.fn()} error="リンクが不正です" />)

    expect(screen.getByRole('alert')).toHaveTextContent('リンクが不正です')
  })
})
