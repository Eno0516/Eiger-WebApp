import { render, screen } from '@testing-library/react'
import { describe, expect, it } from 'vitest'

import { CarLocations } from './CarLocations'

const cars = [
  { id: 'c1', circleId: 'k1', name: 'プリウス', plateNumber: 'a', available: true },
  { id: 'c2', circleId: 'k1', name: 'フィット', plateNumber: 'b', available: true },
]
const report = {
  carId: 'c1', reservationId: 'r1', memberId: 'm1',
  link: 'https://maps.app.goo.gl/x', note: '2階の端', reportedAt: new Date(2026, 11, 16, 9, 5).toISOString(),
}

describe('CarLocations', () => {
  it('申告のある車は、メモと申告時刻を表示し、地図のリンクを新しいタブで開く', () => {
    render(<CarLocations cars={cars} locations={{ c1: report, c2: null }} />)

    expect(screen.getByText('2階の端')).toBeInTheDocument()
    expect(screen.getByText(/12\/16 09:05/)).toBeInTheDocument()
    const link = screen.getByRole('link', { name: '地図を開く' })
    expect(link).toHaveAttribute('href', 'https://maps.app.goo.gl/x')
    expect(link).toHaveAttribute('target', '_blank')
    expect(link).toHaveAttribute('rel', expect.stringContaining('noopener'))
  })

  it('申告のない車は、「申告はありません」と表示する', () => {
    render(<CarLocations cars={cars} locations={{ c1: report, c2: null }} />)

    expect(screen.getByText('申告はありません')).toBeInTheDocument()
  })
})
