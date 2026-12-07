import type { Event } from '../types'

type Props = {
  events: Event[]
  isLoading: boolean
  onCreateClick: () => void
  onDetailClick: (eventId: string) => void
}

// イベント一覧テーブル。
// 「＋イベント作成」ボタン → onCreateClick、各行の「詳細」ボタン → onDetailClick（別タブ）。
export function EventList({ events, isLoading, onCreateClick, onDetailClick }: Props) {
  if (isLoading) {
    return <div role="status" aria-label="読み込み中">Loading...</div>
  }

  return (
    <div>
      <div style={{ textAlign: 'right' }}>
        <button onClick={onCreateClick}>＋イベント作成</button>
      </div>
      <table>
        <thead>
          <tr>
            <th>タイトル</th>
            <th>日付</th>
            <th>確定済み</th>
            <th>操作</th>
          </tr>
        </thead>
        <tbody>
          {events.map((event) => (
            <tr key={event.id}>
              <td>{event.title}</td>
              <td>{event.date}</td>
              <td>{event.confirmedAt ? '確定済み' : '未確定'}</td>
              <td>
                <button onClick={() => onDetailClick(event.id)}>詳細</button>
              </td>
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  )
}
