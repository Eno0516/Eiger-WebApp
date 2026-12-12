import { render, screen } from '@testing-library/react'
import { MemoryRouter, Route, Routes, useLocation } from 'react-router-dom'
import { describe, it, expect, vi, beforeEach } from 'vitest'
import { RequireRegistered } from './RequireRegistered'

const { mockStatus } = vi.hoisted(() => ({ mockStatus: vi.fn() }))

vi.mock('@features/signup', () => ({
  useRegistrationStatus: mockStatus,
}))

function SignUpProbe() {
  const { search } = useLocation()
  return <div data-testid="sign-up">{search}</div>
}

function renderAt(path: string) {
  return render(
    <MemoryRouter initialEntries={[path]}>
      <Routes>
        <Route path="/sign_up" element={<SignUpProbe />} />
        <Route element={<RequireRegistered />}>
          <Route path="/" element={<div>home</div>} />
          <Route path="/club_page/:id" element={<div>club</div>} />
        </Route>
      </Routes>
    </MemoryRouter>,
  )
}

describe('RequireRegistered', () => {
  beforeEach(() => {
    vi.clearAllMocks()
  })

  it('登録が完了していれば、子のルートを表示する', () => {
    mockStatus.mockReturnValue('registered')

    renderAt('/')

    expect(screen.getByText('home')).toBeInTheDocument()
  })

  it('未登録（または必須項目の欠落）なら /sign_up へ飛ばし、元のパスを redirect_url に持たせる', () => {
    mockStatus.mockReturnValue('unregistered')

    renderAt('/club_page/abc?tab=events')

    expect(screen.getByTestId('sign-up')).toHaveTextContent(
      `?redirect_url=${encodeURIComponent('/club_page/abc?tab=events')}`,
    )
  })

  it('取得中は、子も /sign_up も表示しない', () => {
    mockStatus.mockReturnValue('loading')

    renderAt('/')

    expect(screen.queryByText('home')).not.toBeInTheDocument()
    expect(screen.queryByTestId('sign-up')).not.toBeInTheDocument()
  })

  it('登録状況を取得できなかったときは、画面を止めず子を表示する', () => {
    mockStatus.mockReturnValue('unknown')

    renderAt('/')

    expect(screen.getByText('home')).toBeInTheDocument()
  })
})
