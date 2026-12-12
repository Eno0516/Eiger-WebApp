import { render, screen, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'

import type { Car, Reservation } from '../types'
import { MyReservations } from './MyReservations'

const cars: Car[] = [{ id: 'c1', circleId: 'k1', name: 'プリウス', plateNumber: 'a', available: true }]
const make = (over: Partial<Reservation>): Reservation => ({
  id: 'r1', carId: 'c1', circleId: 'k1', memberId: 'm1', status: 'reserved',
  start: new Date(2026, 11, 17, 10).toISOString(),
  end: new Date(2026, 11, 17, 12).toISOString(),
  ...over,
})
const handlers = () => ({ onCancel: vi.fn(), onStart: vi.fn(), onReturn: vi.fn() })

describe('MyReservations', () => {
  it('予約がないときは、その旨を表示する', () => {
    render(<MyReservations cars={cars} reservations={[]} {...handlers()} />)
    expect(screen.getByText('予約はありません')).toBeInTheDocument()
  })

  it('予約済みの予約には、車名・日時・状態と「利用開始」「キャンセル」を出す', () => {
    render(<MyReservations cars={cars} reservations={[make({})]} {...handlers()} />)

    const item = screen.getByRole('listitem')
    expect(within(item).getByText(/プリウス/)).toBeInTheDocument()
    expect(within(item).getByText('予約済み')).toBeInTheDocument()
    expect(within(item).getByRole('button', { name: '利用開始' })).toBeInTheDocument()
    expect(within(item).getByRole('button', { name: 'キャンセル' })).toBeInTheDocument()
  })

  it('「利用開始」を押すと、その予約の ID で onStart が呼ばれる', async () => {
    const h = handlers()
    render(<MyReservations cars={cars} reservations={[make({ id: 'r9' })]} {...h} />)

    await userEvent.click(screen.getByRole('button', { name: '利用開始' }))

    expect(h.onStart).toHaveBeenCalledWith('r9')
  })

  it('「キャンセル」を押すと、その予約の ID で onCancel が呼ばれる', async () => {
    const h = handlers()
    render(<MyReservations cars={cars} reservations={[make({ id: 'r9' })]} {...h} />)

    await userEvent.click(screen.getByRole('button', { name: 'キャンセル' }))

    expect(h.onCancel).toHaveBeenCalledWith('r9')
  })

  it('利用中の予約には「返却」だけを出し、開始・キャンセルは出さない', () => {
    render(<MyReservations cars={cars} reservations={[make({ status: 'in_use' })]} {...handlers()} />)

    expect(screen.getByRole('button', { name: '返却する' })).toBeInTheDocument()
    expect(screen.queryByRole('button', { name: '利用開始' })).not.toBeInTheDocument()
    expect(screen.queryByRole('button', { name: 'キャンセル' })).not.toBeInTheDocument()
  })

  it('返却は、走行距離・メモ・駐車位置を入力して送る', async () => {
    const h = handlers()
    render(<MyReservations cars={cars} reservations={[make({ id: 'r9', status: 'in_use' })]} {...h} />)

    await userEvent.click(screen.getByRole('button', { name: '返却する' }))
    await userEvent.type(screen.getByLabelText('走行距離（km）'), '35')
    await userEvent.type(screen.getByLabelText('メモ'), 'きれいにしました')
    await userEvent.type(screen.getByLabelText('駐車位置のリンク（任意）'), 'https://maps.example/p')
    await userEvent.click(screen.getByRole('button', { name: '返却を確定する' }))

    expect(h.onReturn).toHaveBeenCalledWith('r9', {
      distanceKm: 35,
      note: 'きれいにしました',
      parkingLink: 'https://maps.example/p',
    })
  })

  it('走行距離が未入力のままでは、返却を送らない', async () => {
    const h = handlers()
    render(<MyReservations cars={cars} reservations={[make({ status: 'in_use' })]} {...h} />)

    await userEvent.click(screen.getByRole('button', { name: '返却する' }))
    await userEvent.click(screen.getByRole('button', { name: '返却を確定する' }))

    expect(h.onReturn).not.toHaveBeenCalled()
    expect(screen.getByRole('alert')).toHaveTextContent('走行距離')
  })

  it('返却済み・キャンセル済みの予約には、操作ボタンを出さない', () => {
    render(
      <MyReservations
        cars={cars}
        reservations={[make({ id: 'a', status: 'returned' }), make({ id: 'b', status: 'cancelled' })]}
        {...handlers()}
      />,
    )

    expect(screen.queryByRole('button')).not.toBeInTheDocument()
    expect(screen.getByText('返却済み')).toBeInTheDocument()
    expect(screen.getByText('キャンセル済み')).toBeInTheDocument()
  })

  it('操作の失敗は、メッセージを表示する', () => {
    render(<MyReservations cars={cars} reservations={[make({})]} error="この予約は、今の状態ではその操作ができません" {...handlers()} />)
    expect(screen.getByRole('alert')).toHaveTextContent('今の状態では')
  })
})
