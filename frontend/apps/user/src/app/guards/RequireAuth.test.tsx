import { render, screen } from '@testing-library/react'
import { MemoryRouter, Route, Routes, useLocation } from 'react-router-dom'
import { describe, it, expect, vi } from 'vitest'
import { RequireAuth } from './RequireAuth'

vi.mock('@eiger/shared/hooks', () => ({
  useAuth: () => ({ isAuthenticated: false }),
}))

function LoginProbe() {
  const { search } = useLocation()
  return <div data-testid="login">{search}</div>
}

describe('RequireAuth', () => {
  it('未認証のとき /login へ飛ばし、LINE から戻ったときのクエリ（code など）を落とさない', () => {
    render(
      <MemoryRouter initialEntries={['/?code=abc&state=xyz']}>
        <Routes>
          <Route path="/login" element={<LoginProbe />} />
          <Route element={<RequireAuth />}>
            <Route path="/" element={<div>home</div>} />
          </Route>
        </Routes>
      </MemoryRouter>,
    )

    expect(screen.getByTestId('login')).toHaveTextContent('?code=abc&state=xyz')
  })
})
