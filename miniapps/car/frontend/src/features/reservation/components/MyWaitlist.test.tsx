import { render, screen, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'

import type { Car, WaitlistEntry } from '../types'
import { MyWaitlist } from './MyWaitlist'

const cars: Car[] = [{ id: 'c1', circleId: 'k1', name: 'プリウス', plateNumber: 'a', available: true }]
const make = (over: Partial<WaitlistEntry>): WaitlistEntry => ({
  id: 'w1', carId: 'c1', circleId: 'k1', memberId: 'm1', status: 'waiting',
  start: new Date(2026, 11, 17, 10).toISOString(),
  end: new Date(2026, 11, 17, 12).toISOString(),
  createdAt: new Date(2026, 11, 16, 8).toISOString(),
  ...over,
})

describe('MyWaitlist', () => {
  it('キャンセル待ちがないときは、その旨を表示する', () => {
    render(<MyWaitlist cars={cars} entries={[]} onWithdraw={vi.fn()} />)

    expect(screen.getByText('キャンセル待ちはありません')).toBeInTheDocument()
  })

  it('キャンセル待ちごとに、車名と希望の日時と「取り消す」を出す', () => {
    render(<MyWaitlist cars={cars} entries={[make({})]} onWithdraw={vi.fn()} />)

    const item = screen.getByRole('listitem')
    expect(within(item).getByText(/プリウス/)).toHaveTextContent('12/17 10:00 – 12/17 12:00')
    expect(within(item).getByRole('button', { name: '取り消す' })).toBeInTheDocument()
  })

  it('「取り消す」を押すと、そのキャンセル待ちの ID で onWithdraw が呼ばれる', async () => {
    const onWithdraw = vi.fn()
    render(<MyWaitlist cars={cars} entries={[make({ id: 'w9' })]} onWithdraw={onWithdraw} />)

    await userEvent.click(screen.getByRole('button', { name: '取り消す' }))

    expect(onWithdraw).toHaveBeenCalledWith('w9')
  })
})
