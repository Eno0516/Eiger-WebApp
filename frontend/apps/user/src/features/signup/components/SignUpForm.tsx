import { useState } from 'react'
import type { SignUpInput } from '../hooks/useSignUp'

interface SignUpFormProps {
  isSubmitting: boolean
  onSubmit: (input: SignUpInput) => void
}

/** 初期登録の入力欄。値は props の onSubmit で親へ渡すだけ（API は呼ばない）。 */
export function SignUpForm({ isSubmitting, onSubmit }: SignUpFormProps) {
  const [displayName, setDisplayName] = useState('')
  const [university, setUniversity] = useState('')
  const [faculty, setFaculty] = useState('')
  const [grade, setGrade] = useState('')

  const handleSubmit = (e: React.FormEvent) => {
    e.preventDefault()
    onSubmit({ displayName, university, faculty, grade: Number(grade) })
  }

  return (
    <form onSubmit={handleSubmit} data-testid="sign-up-form">
      <label>
        部内あだ名（本名は入力しないでください）
        <input required value={displayName} onChange={(e) => setDisplayName(e.target.value)} />
      </label>
      <label>
        大学
        <input required value={university} onChange={(e) => setUniversity(e.target.value)} />
      </label>
      <label>
        学部
        <input required value={faculty} onChange={(e) => setFaculty(e.target.value)} />
      </label>
      <label>
        学年
        <input
          required
          type="number"
          min={1}
          max={9}
          value={grade}
          onChange={(e) => setGrade(e.target.value)}
        />
      </label>
      <button type="submit" disabled={isSubmitting}>
        {isSubmitting ? '送信中...' : '登録する'}
      </button>
    </form>
  )
}
