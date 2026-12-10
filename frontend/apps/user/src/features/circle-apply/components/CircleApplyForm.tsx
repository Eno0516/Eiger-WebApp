import { useState } from 'react'
import type { CircleApplyInput } from '../hooks/useApplyToCircle'

interface CircleApplyFormProps {
  isSubmitting: boolean
  onSubmit: (input: CircleApplyInput) => void
}

/** サークル申請の入力欄。値は props の onSubmit で親へ渡すだけ（API は呼ばない）。 */
export function CircleApplyForm({ isSubmitting, onSubmit }: CircleApplyFormProps) {
  const [realName, setRealName] = useState('')
  const [studentId, setStudentId] = useState('')

  const handleSubmit = (e: React.FormEvent) => {
    e.preventDefault()
    onSubmit({ realName, studentId })
  }

  return (
    <form onSubmit={handleSubmit} data-testid="circle-apply-form">
      <p>本名と学籍番号は、このサークルの名簿作成・連絡のためにのみ使い、サークルの管理者だけが見られます。</p>
      <label>
        本名
        <input required value={realName} onChange={(e) => setRealName(e.target.value)} />
      </label>
      <label>
        学籍番号
        <input required value={studentId} onChange={(e) => setStudentId(e.target.value)} />
      </label>
      <button type="submit" disabled={isSubmitting}>
        {isSubmitting ? '送信中...' : '申請する'}
      </button>
    </form>
  )
}
