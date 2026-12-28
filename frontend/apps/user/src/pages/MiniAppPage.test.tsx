import { render, screen } from '@testing-library/react'
import { MemoryRouter, Route, Routes } from 'react-router-dom'
import { beforeEach, describe, expect, it, vi } from 'vitest'

import { MiniAppPage } from './MiniAppPage'

const { mockStatusOf, mockIsAdminOf, mockIsLoading } = vi.hoisted(() => ({
  mockStatusOf: vi.fn(),
  mockIsAdminOf: vi.fn(),
  mockIsLoading: vi.fn(),
}))

vi.mock('../features/home', () => ({
  useCircleMemberships: () => ({ statusOf: mockStatusOf, isAdminOf: mockIsAdminOf, isLoading: mockIsLoading() }),
}))

// 本物のミニアプリは通信するため、registry を差し替えて「渡された props」だけを確認する
vi.mock('@app/miniapps/registry', () => ({
  findMiniapp: (id: string) =>
    id === 'car'
      ? { manifest: { id: 'car', name: '車の予約' }, Panel: ({ circleId, isAdmin }: { circleId: string; isAdmin: boolean }) => (
          <div>
            panel:{circleId}:{isAdmin ? 'admin' : 'member'}
          </div>
        ),
      }
      : undefined,
}))

function renderAt(path: string) {
  return render(
    <MemoryRouter initialEntries={[path]}>
      <Routes>
        <Route path="/club_page/:circleUUID/apps/:appId" element={<MiniAppPage />} />
        <Route path="/club_page/:circleUUID" element={<div>launcher</div>} />
        <Route path="/" element={<div>home</div>} />
      </Routes>
    </MemoryRouter>,
  )
}

describe('MiniAppPage', () => {
  beforeEach(() => {
    mockStatusOf.mockReturnValue('member')
    mockIsAdminOf.mockReturnValue(false)
    mockIsLoading.mockReturnValue(false)
  })

  it('参加済みのサークルでは、ミニアプリの Panel をそのサークルの ID で表示する', () => {
    renderAt('/club_page/k1/apps/car')

    expect(screen.getByText('panel:k1:member')).toBeInTheDocument()
  })

  it('そのサークルの管理者には、管理者であることを Panel に渡す', () => {
    mockIsAdminOf.mockReturnValue(true)
    renderAt('/club_page/k1/apps/car')

    expect(mockIsAdminOf).toHaveBeenCalledWith('k1')
    expect(screen.getByText('panel:k1:admin')).toBeInTheDocument()
  })

  it('登録されていないミニアプリは、サークルのランチャーへ戻す', () => {
    renderAt('/club_page/k1/apps/unknown')

    expect(screen.getByText('launcher')).toBeInTheDocument()
  })

  it('参加状況を読み込み中は、ホームへ戻さずに待つ', () => {
    mockIsLoading.mockReturnValue(true)
    mockStatusOf.mockReturnValue('none')
    renderAt('/club_page/k1/apps/car')

    expect(screen.getByRole('status')).toBeInTheDocument()
    expect(screen.queryByText('home')).not.toBeInTheDocument()
  })

  it('参加済みでないサークルでは、ホームへ戻す', () => {
    mockStatusOf.mockReturnValue('pending')
    renderAt('/club_page/k1/apps/car')

    expect(screen.getByText('home')).toBeInTheDocument()
  })
})
