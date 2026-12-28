import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'

import type { Car } from '../types'
import { ReservationForm } from './ReservationForm'

const cars: Car[] = [
  { id: 'c1', circleId: 'k1', name: 'プリウス', plateNumber: 'a', available: true },
  { id: 'c2', circleId: 'k1', name: 'ハイエース', plateNumber: 'b', available: false },
]

describe('ReservationForm', () => {
  it('車・開始・終了を入力して送信すると、その内容で onSubmit が呼ばれる', async () => {
    const onSubmit = vi.fn()
    render(<ReservationForm cars={cars} onSubmit={onSubmit} isSubmitting={false} />)

    await userEvent.type(screen.getByLabelText('開始'), '2026-12-20T10:00')
    await userEvent.type(screen.getByLabelText('終了'), '2026-12-20T12:00')
    await userEvent.click(screen.getByRole('button', { name: '予約する' }))

    expect(onSubmit).toHaveBeenCalledWith({
      carId: 'c1',
      start: new Date(2026, 11, 20, 10, 0),
      end: new Date(2026, 11, 20, 12, 0),
    })
  })

  it('開始か終了が未入力のままでは送信できない', async () => {
    const onSubmit = vi.fn()
    render(<ReservationForm cars={cars} onSubmit={onSubmit} isSubmitting={false} />)

    await userEvent.click(screen.getByRole('button', { name: '予約する' }))

    expect(onSubmit).not.toHaveBeenCalled()
  })

  it('終了が開始より前のときは、送信せずにその旨を伝える', async () => {
    const onSubmit = vi.fn()
    render(<ReservationForm cars={cars} onSubmit={onSubmit} isSubmitting={false} />)

    await userEvent.type(screen.getByLabelText('開始'), '2026-12-20T12:00')
    await userEvent.type(screen.getByLabelText('終了'), '2026-12-20T10:00')
    await userEvent.click(screen.getByRole('button', { name: '予約する' }))

    expect(onSubmit).not.toHaveBeenCalled()
    expect(screen.getByRole('alert')).toHaveTextContent('終了は開始より後')
  })

  it('利用できない車は選べない', async () => {
    render(<ReservationForm cars={cars} onSubmit={vi.fn()} isSubmitting={false} />)

    await userEvent.click(screen.getByRole('combobox', { name: '車' }))

    expect(screen.getByRole('option', { name: /ハイエース/ })).toHaveAttribute('aria-disabled', 'true')
  })

  it('送信中はボタンを押せない', () => {
    render(<ReservationForm cars={cars} onSubmit={vi.fn()} isSubmitting />)

    expect(screen.getByRole('button', { name: '予約する' })).toBeDisabled()
  })

  it('サーバーから返ったエラーを表示する', () => {
    render(<ReservationForm cars={cars} onSubmit={vi.fn()} isSubmitting={false} error="その時間帯は、すでに別の予約があります" />)

    expect(screen.getByRole('alert')).toHaveTextContent('すでに別の予約')
  })

  describe('キャンセル待ち', () => {
    const fill = async () => {
      await userEvent.type(screen.getByLabelText('開始'), '2026-12-20T10:00')
      await userEvent.type(screen.getByLabelText('終了'), '2026-12-20T12:00')
    }

    it('キャンセル待ちができる状態でなければ、申請ボタンは出ない', () => {
      render(<ReservationForm cars={cars} onSubmit={vi.fn()} isSubmitting={false} />)

      expect(screen.queryByRole('button', { name: 'キャンセル待ちを申請' })).not.toBeInTheDocument()
    })

    it('予約が重なって断られたあと、申請ボタンを押すと、同じ車と時間帯で onWaitlist が呼ばれる', async () => {
      const onWaitlist = vi.fn()
      const { rerender } = render(<ReservationForm cars={cars} onSubmit={vi.fn()} isSubmitting={false} />)
      await fill()
      await userEvent.click(screen.getByRole('button', { name: '予約する' }))
      rerender(
        <ReservationForm cars={cars} onSubmit={vi.fn()} isSubmitting={false} error="重なっています" canWaitlist onWaitlist={onWaitlist} />,
      )

      await userEvent.click(screen.getByRole('button', { name: 'キャンセル待ちを申請' }))

      expect(onWaitlist).toHaveBeenCalledWith({
        carId: 'c1',
        start: new Date(2026, 11, 20, 10, 0),
        end: new Date(2026, 11, 20, 12, 0),
      })
    })

    it('断られたあとに時間帯を変えると、申請ボタンは消える（変えた時間帯はまず予約を試す）', async () => {
      const { rerender } = render(<ReservationForm cars={cars} onSubmit={vi.fn()} isSubmitting={false} />)
      await fill()
      await userEvent.click(screen.getByRole('button', { name: '予約する' }))
      rerender(<ReservationForm cars={cars} onSubmit={vi.fn()} isSubmitting={false} canWaitlist onWaitlist={vi.fn()} />)

      await userEvent.clear(screen.getByLabelText('終了'))
      await userEvent.type(screen.getByLabelText('終了'), '2026-12-20T13:00')

      expect(screen.queryByRole('button', { name: 'キャンセル待ちを申請' })).not.toBeInTheDocument()
    })

    it('申請できたことを知らせるメッセージを表示する', () => {
      render(<ReservationForm cars={cars} onSubmit={vi.fn()} isSubmitting={false} notice="キャンセル待ちを申請しました" />)

      expect(screen.getByRole('alert')).toHaveTextContent('キャンセル待ちを申請しました')
    })
  })
})
