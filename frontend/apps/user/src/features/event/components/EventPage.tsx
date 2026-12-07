import type { EventDetail, MyParticipantStatus, ConfirmedMember } from '../types'

type Props = {
  event: EventDetail
  myStatus: MyParticipantStatus
  confirmedMembers: ConfirmedMember[] // confirmed のときのみ表示
  isLoading: boolean
  onApply: () => void  // フォーム回答後に参加申請 API を叩く
}

// イベント詳細ページ。参加ステータスによって表示を切り替える。
//
// myStatus ごとの表示:
//   none     → タイトル・日付・説明 + 「フォームに回答する」ボタン（LIFF を開く）
//   applied  → 上記 + 「審査中」バッジ（ボタンは非表示）
//   rejected → 「今回は参加できません」メッセージ
//   confirmed → 上記 + 参加メンバー一覧 + LINE グループリンク
export function EventPage({ event, myStatus, confirmedMembers, isLoading, onApply }: Props) {
  const handleFormClick = () => {
    const win = window.open(event.liffUrl, '_blank')
    if (win) {
      const timer = setInterval(() => {
        if (win.closed) {
          clearInterval(timer)
          onApply()
        }
      }, 500)
    }
  }

  return (
    <div data-testid="event-page">
      <h1>{event.title}</h1>
      <p>{event.date}</p>
      <p>{event.description}</p>

      {myStatus === 'none' && (
        <button onClick={handleFormClick} disabled={isLoading} data-testid="event-apply-form-button">
          フォームに回答する
        </button>
      )}

      {myStatus === 'applied' && (
        <span data-testid="event-status-applied">審査中</span>
      )}

      {myStatus === 'rejected' && (
        <p data-testid="event-status-rejected">今回は参加できません</p>
      )}

      {myStatus === 'confirmed' && (
        <div>
          <ul data-testid="event-confirmed-members">
            {confirmedMembers.map((m) => (
              <li key={m.userId}>{m.userId}</li>
            ))}
          </ul>
          {event.confirmedAt && (
            <a href={event.lineGroupUrl} target="_blank" rel="noreferrer" data-testid="event-line-group-link">
              LINE グループに参加する
            </a>
          )}
        </div>
      )}
    </div>
  )
}

