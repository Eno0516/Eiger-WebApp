import { useState } from 'react'
import type { EventParticipant, ParticipantStatus, BulkParticipantUpdate } from '../types'

type Props = {
  participants: EventParticipant[]
  isLoading: boolean
  isConfirmed: boolean
  onStatusChange: (userId: string, status: ParticipantStatus) => void
  onRandomSelect: (count: number) => void // フロントでランダム選出して結果を親に渡す
  onBulkUpdate: (updates: BulkParticipantUpdate[]) => void
  onConfirm: () => void
}

const STATUSES: ParticipantStatus[] = ['applied', 'confirmed', 'rejected']

// 参加者管理テーブル。
// 個別ステータス変更・ランダム選出・一括確定を担当する。
// ランダム選出はフロント完結: count 人を applied からランダムに選び confirmed に変更して onBulkUpdate を呼ぶ。
export function ParticipantList({ participants, isLoading, isConfirmed, onStatusChange, onBulkUpdate, onConfirm }: Props) {
  const [randomCount, setRandomCount] = useState(1)

  if (isLoading) {
    return <div role="status" aria-label="読み込み中">Loading...</div>
  }

  const handleRandomSelect = () => {
    const applied = participants.filter((p) => p.status === 'applied')
    const shuffled = [...applied].sort(() => Math.random() - 0.5)
    const selected = shuffled.slice(0, randomCount)
    const updates: BulkParticipantUpdate[] = selected.map((p) => ({
      userId: p.userId,
      status: 'confirmed',
    }))
    onBulkUpdate(updates)
  }

  return (
    <div>
      <table>
        <thead>
          <tr>
            <th>ユーザーID</th>
            <th>ステータス</th>
            <th>参加日</th>
          </tr>
        </thead>
        <tbody>
          {participants.map((p) => (
            <tr key={p.userId} data-testid="participant-row" data-user-id={p.userId}>
              <td>{p.userId}</td>
              <td>
                <select
                  aria-label={`${p.userId}-status`}
                  data-testid="participant-status-select"
                  value={p.status}
                  onChange={(e) => onStatusChange(p.userId, e.target.value as ParticipantStatus)}
                >
                  {STATUSES.map((s) => (
                    <option key={s} value={s}>{s}</option>
                  ))}
                </select>
              </td>
              <td>{p.joinedAt}</td>
            </tr>
          ))}
        </tbody>
      </table>

      <div>
        <label htmlFor="random-count">ランダム選出人数</label>
        <input
          id="random-count"
          type="number"
          min={1}
          value={randomCount}
          onChange={(e) => setRandomCount(Number(e.target.value))}
        />
        <button type="button" onClick={handleRandomSelect}>
          ランダム選出
        </button>
      </div>

      <button
        type="button"
        onClick={onConfirm}
        disabled={isConfirmed}
        data-testid="event-confirm-button"
      >
        確定
      </button>
    </div>
  )
}
