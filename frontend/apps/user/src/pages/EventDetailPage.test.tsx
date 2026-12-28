import { render, screen } from '@testing-library/react'
import { MemoryRouter, Route, Routes } from 'react-router-dom'
import { describe, expect, it, vi } from 'vitest'

import { EventDetailPage } from './EventDetailPage'

// 本物のミニアプリは通信するため差し替えて、「URL の ID と、HTTP クライアントが渡るか」だけを確認する
vi.mock('@eiger/event', () => ({
  EventDetailPanel: ({ eventId, client }: { eventId: string; client: { get: unknown } }) => (
    <div>
      event-panel:{eventId}:{typeof client.get}
    </div>
  ),
}))

describe('EventDetailPage', () => {
  it('URL(/events/:eventId)のイベント ID を、イベントのページに渡す', () => {
    render(
      <MemoryRouter initialEntries={['/events/abc123']}>
        <Routes>
          <Route path="/events/:eventId" element={<EventDetailPage />} />
        </Routes>
      </MemoryRouter>,
    )

    expect(screen.getByText('event-panel:abc123:function')).toBeInTheDocument()
  })
})
