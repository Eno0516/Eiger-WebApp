import { useState } from 'react'
import type { SignUpInput } from '../hooks/useSignUp'
import {
  DISPLAY_NAME_HELP,
  DISPLAY_NAME_MAX_LENGTH,
  DISPLAY_NAME_PATTERN,
  isValidDisplayName,
} from '../utils/displayName'
import { GRADE_OPTIONS, type Grade } from '../utils/grades'

interface SignUpFormProps {
  isSubmitting: boolean
  onSubmit: (input: SignUpInput) => void
}

/** 初期登録の入力欄。値は props の onSubmit で親へ渡すだけ（API は呼ばない）。 */
export function SignUpForm({ isSubmitting, onSubmit }: SignUpFormProps) {
  const [displayName, setDisplayName] = useState('')
  const [university, setUniversity] = useState('')
  const [faculty, setFaculty] = useState('')
  const [grade, setGrade] = useState<Grade | ''>('')

  const handleSubmit = (e: React.FormEvent) => {
    e.preventDefault()
    if (!isValidDisplayName(displayName) || grade === '') return
    onSubmit({ displayName, university, faculty, grade })
  }

  return (
    <form onSubmit={handleSubmit} data-testid="sign-up-form">
      <label>
        部内あだ名
        <input
          required
          value={displayName}
          maxLength={DISPLAY_NAME_MAX_LENGTH}
          pattern={DISPLAY_NAME_PATTERN}
          title={DISPLAY_NAME_HELP}
          aria-describedby="display-name-help"
          onChange={(e) => setDisplayName(e.target.value)}
        />
      </label>
      <small id="display-name-help">{DISPLAY_NAME_HELP}</small>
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
        <select required value={grade} onChange={(e) => setGrade(e.target.value as Grade)}>
          <option value="" disabled>
            選択してください
          </option>
          {GRADE_OPTIONS.map((o) => (
            <option key={o.value} value={o.value}>
              {o.label}
            </option>
          ))}
        </select>
      </label>
      <button type="submit" disabled={isSubmitting}>
        {isSubmitting ? '送信中...' : '登録する'}
      </button>
    </form>
  )
}
