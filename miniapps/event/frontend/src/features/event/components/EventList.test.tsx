import { render, screen } from '@testing-library/react'
import { describe, expect, it } from 'vitest'

import { EventList } from './EventList'

describe('EventList', () => {
  it('イベントを、タイトル・日付・告知つきで並べる', () => {
    render(
      <EventList
        events={[
          { id: 'e1', title: '新歓BBQ', date: '2026-12-24', description: 'みんなで焼肉' },
          { id: 'e2', title: '忘年会', date: '2026-12-20', description: '' },
        ]}
      />,
    )

    const items = screen.getAllByRole('listitem')
    expect(items).toHaveLength(2)
    expect(items[0]).toHaveTextContent('新歓BBQ')
    expect(items[0]).toHaveTextContent('2026/12/24')
    expect(items[0]).toHaveTextContent('みんなで焼肉')
    expect(items[1]).toHaveTextContent('忘年会')
  })

  it('タイトルは、そのイベントのページ(/events/{id})へのリンクになる', () => {
    render(<EventList events={[{ id: 'e1', title: '新歓BBQ', date: '2026-12-24', description: '' }]} />)

    expect(screen.getByRole('link', { name: '新歓BBQ' })).toHaveAttribute('href', '/events/e1')
  })

  it('イベントがないときは、その旨を表示する', () => {
    render(<EventList events={[]} />)

    expect(screen.getByText('まだイベントがありません')).toBeInTheDocument()
    expect(screen.queryByRole('listitem')).not.toBeInTheDocument()
  })

  it('管理者向けには、各イベントに「管理」(/events/{id}/manage)へのリンクが付く', () => {
    render(<EventList events={[{ id: 'e1', title: '新歓BBQ', date: '2026-12-24', description: '' }]} showManage />)

    expect(screen.getByRole('link', { name: '管理' })).toHaveAttribute('href', '/events/e1/manage')
  })

  it('管理者でなければ、「管理」のリンクは出ない', () => {
    render(<EventList events={[{ id: 'e1', title: '新歓BBQ', date: '2026-12-24', description: '' }]} />)

    expect(screen.queryByRole('link', { name: '管理' })).not.toBeInTheDocument()
  })
})
