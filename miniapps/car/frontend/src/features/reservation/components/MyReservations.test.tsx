import { fireEvent, render, screen, waitFor, within } from '@testing-library/react'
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
const handlers = () => ({ onCancel: vi.fn(), onReschedule: vi.fn(), onStart: vi.fn(), onReturn: vi.fn() })

describe('MyReservations', () => {
  it('予約がないときは、その旨を表示する', () => {
    render(<MyReservations cars={cars} reservations={[]} {...handlers()} />)
    expect(screen.getByText('予約はありません')).toBeInTheDocument()
  })

  it('予約済みの予約には、車名・日時・状態と「利用開始」「日時を変更」「キャンセル」を出す', () => {
    render(<MyReservations cars={cars} reservations={[make({})]} {...handlers()} />)

    const item = screen.getByRole('listitem')
    expect(within(item).getByText(/プリウス/)).toBeInTheDocument()
    expect(within(item).getByText('予約済み')).toBeInTheDocument()
    expect(within(item).getByRole('button', { name: '利用開始' })).toBeInTheDocument()
    expect(within(item).getByRole('button', { name: '日時を変更' })).toBeInTheDocument()
    expect(within(item).getByRole('button', { name: 'キャンセル' })).toBeInTheDocument()
  })

  it('「日時を変更」を押すと、今の日時が入った入力が出て、直した日時で onReschedule が呼ばれる', async () => {
    const h = handlers()
    render(<MyReservations cars={cars} reservations={[make({ id: 'r9' })]} {...h} />)

    await userEvent.click(screen.getByRole('button', { name: '日時を変更' }))
    const start = screen.getByLabelText('変更後の開始')
    const end = screen.getByLabelText('変更後の終了')
    expect(start).toHaveValue('2026-12-17T10:00')
    expect(end).toHaveValue('2026-12-17T12:00')

    fireEvent.change(start, { target: { value: '2026-12-18T09:30' } })
    fireEvent.change(end, { target: { value: '2026-12-18T11:00' } })
    await userEvent.click(screen.getByRole('button', { name: '変更を確定する' }))

    expect(h.onReschedule).toHaveBeenCalledWith('r9', new Date(2026, 11, 18, 9, 30), new Date(2026, 11, 18, 11, 0))
  })

  it('日時の変更が成功したら、変更の入力を閉じて「日時を変更」に戻る', async () => {
    const h = { ...handlers(), onReschedule: vi.fn().mockResolvedValue(true) }
    render(<MyReservations cars={cars} reservations={[make({})]} {...h} />)

    await userEvent.click(screen.getByRole('button', { name: '日時を変更' }))
    await userEvent.click(screen.getByRole('button', { name: '変更を確定する' }))

    expect(await screen.findByRole('button', { name: '日時を変更' })).toBeInTheDocument()
    expect(screen.queryByLabelText('変更後の開始')).not.toBeInTheDocument()
  })

  it('日時の変更が失敗したら、変更の入力は開いたままにして直せるようにする', async () => {
    const h = { ...handlers(), onReschedule: vi.fn().mockResolvedValue(false) }
    render(<MyReservations cars={cars} reservations={[make({})]} {...h} />)

    await userEvent.click(screen.getByRole('button', { name: '日時を変更' }))
    await userEvent.click(screen.getByRole('button', { name: '変更を確定する' }))

    await waitFor(() => expect(h.onReschedule).toHaveBeenCalled())
    expect(screen.getByLabelText('変更後の開始')).toBeInTheDocument()
  })

  it('終了が開始以前の日時には変更できず、onReschedule は呼ばれない', async () => {
    const h = handlers()
    render(<MyReservations cars={cars} reservations={[make({})]} {...h} />)

    await userEvent.click(screen.getByRole('button', { name: '日時を変更' }))
    fireEvent.change(screen.getByLabelText('変更後の終了'), { target: { value: '2026-12-17T09:00' } })
    await userEvent.click(screen.getByRole('button', { name: '変更を確定する' }))

    expect(h.onReschedule).not.toHaveBeenCalled()
    expect(screen.getByRole('alert')).toHaveTextContent('終了は開始より後')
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

  it('利用中の予約には「返却」だけを出し、開始・日時の変更・キャンセルは出さない', () => {
    render(<MyReservations cars={cars} reservations={[make({ status: 'in_use' })]} {...handlers()} />)

    expect(screen.getByRole('button', { name: '返却する' })).toBeInTheDocument()
    expect(screen.queryByRole('button', { name: '利用開始' })).not.toBeInTheDocument()
    expect(screen.queryByRole('button', { name: '日時を変更' })).not.toBeInTheDocument()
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

  it('過去の予約（返却済み・キャンセル済み）は、初めは閉じていて見えない', () => {
    render(
      <MyReservations
        cars={cars}
        reservations={[make({ id: 'a', status: 'returned' }), make({ id: 'b', status: 'cancelled' })]}
        {...handlers()}
      />,
    )

    expect(screen.queryByRole('listitem')).not.toBeInTheDocument()
    expect(screen.queryByText('返却済み')).not.toBeInTheDocument()
    expect(screen.getByRole('button', { name: '過去の予約（2件）を表示' })).toBeInTheDocument()
  })

  it('過去の予約は、開くと見えて、操作ボタンは出さない。閉じるとまた隠れる', async () => {
    render(
      <MyReservations
        cars={cars}
        reservations={[make({ id: 'a', status: 'returned' }), make({ id: 'b', status: 'cancelled' })]}
        {...handlers()}
      />,
    )

    await userEvent.click(screen.getByRole('button', { name: '過去の予約（2件）を表示' }))
    expect(screen.getByText('返却済み')).toBeInTheDocument()
    expect(screen.getByText('キャンセル済み')).toBeInTheDocument()
    expect(screen.getAllByRole('button')).toHaveLength(1) // 閉じるボタンだけ

    await userEvent.click(screen.getByRole('button', { name: '過去の予約を閉じる' }))
    expect(screen.queryByText('返却済み')).not.toBeInTheDocument()
  })

  it('過去の予約がないときは、開閉の操作を出さない', () => {
    render(<MyReservations cars={cars} reservations={[make({})]} {...handlers()} />)
    expect(screen.queryByRole('button', { name: /過去の予約/ })).not.toBeInTheDocument()
  })

  it('利用中を一番上に、次に予約済みを開始の早い順に並べる', () => {
    const at = (day: number) => ({
      start: new Date(2026, 11, day, 10).toISOString(),
      end: new Date(2026, 11, day, 12).toISOString(),
    })
    render(
      <MyReservations
        cars={cars}
        reservations={[
          make({ id: 'late', ...at(25) }),
          make({ id: 'using', status: 'in_use', ...at(28) }),
          make({ id: 'soon', ...at(18) }),
        ]}
        {...handlers()}
      />,
    )

    const items = screen.getAllByRole('listitem')
    expect(items[0]).toHaveTextContent('利用中')
    expect(items[1]).toHaveTextContent('12/18')
    expect(items[2]).toHaveTextContent('12/25')
  })

  it('過去の予約は、新しいものから順に並べる', async () => {
    const at = (day: number) => ({
      start: new Date(2026, 11, day, 10).toISOString(),
      end: new Date(2026, 11, day, 12).toISOString(),
    })
    render(
      <MyReservations
        cars={cars}
        reservations={[
          make({ id: 'old', status: 'returned', ...at(1) }),
          make({ id: 'new', status: 'cancelled', ...at(10) }),
        ]}
        {...handlers()}
      />,
    )

    await userEvent.click(screen.getByRole('button', { name: /過去の予約/ }))
    const items = screen.getAllByRole('listitem')
    expect(items[0]).toHaveTextContent('12/10')
    expect(items[1]).toHaveTextContent('12/1 ')
  })

  it('操作の失敗は、メッセージを表示する', () => {
    render(<MyReservations cars={cars} reservations={[make({})]} error="この予約は、今の状態ではその操作ができません" {...handlers()} />)
    expect(screen.getByRole('alert')).toHaveTextContent('今の状態では')
  })
})
