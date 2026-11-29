import type { Circle } from '../types'

type Props = {
  circles: Circle[]
  isLoading: boolean
  onCreateClick: () => void
  onDetailClick: (circleId: string) => void
}

// サークル一覧テーブル。
// 「＋サークル作成」ボタン押下で onCreateClick、各行の詳細ボタンで onDetailClick（別タブ）。
export function CircleList({ circles, isLoading, onCreateClick, onDetailClick }: Props) {
  if (isLoading) {
    return <div role="status" aria-label="読み込み中">Loading...</div>
  }

  return (
    <div>
      <div style={{ textAlign: 'right' }}>
        <button onClick={onCreateClick} data-testid="circle-create-button">＋サークル作成</button>
      </div>
      <table>
        <thead>
          <tr>
            <th>ID</th>
            <th>名前</th>
            <th>説明</th>
            <th>作成日</th>
            <th>操作</th>
          </tr>
        </thead>
        <tbody>
          {circles.map((circle) => (
            <tr key={circle.id} data-testid="circle-list-item">
              <td>{circle.id}</td>
              <td>{circle.name}</td>
              <td>{circle.description}</td>
              <td>{circle.createdAt}</td>
              <td>
                <button onClick={() => onDetailClick(circle.id)}>詳細</button>
              </td>
            </tr>
          ))}
        </tbody>
      </table>
    </div>
  )
}
