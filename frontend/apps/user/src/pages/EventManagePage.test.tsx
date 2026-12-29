import { render, screen } from '@testing-library/react'
import { MemoryRouter, Route, Routes } from 'react-router-dom'
import { describe, expect, it, vi } from 'vitest'

import { EventManagePage } from './EventManagePage'

// 本物のミニアプリは通信するため差し替えて、「URL の ID と、HTTP クライアントが渡るか」だけを確認する
vi.mock('@eiger/event', () => ({
  EventManagePanel: ({ eventId, client }: { eventId: string; client: { put: unknown } }) => (
    <div>
      manage-panel:{eventId}:{typeof client.put}
    </div>
  ),
}))

describe('EventManagePage', () => {
  it('URL(/events/:eventId/manage)のイベント ID を、管理ページに渡す', () => {
    render(
      <MemoryRouter initialEntries={['/events/abc123/manage']}>
        <Routes>
          <Route path="/events/:eventId/manage" element={<EventManagePage />} />
        </Routes>
      </MemoryRouter>,
    )

    expect(screen.getByText('manage-panel:abc123:function')).toBeInTheDocument()
  })
})
