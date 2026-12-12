import { useState } from 'react'
import Button from '@mui/material/Button'
import Stack from '@mui/material/Stack'
import TextField from '@mui/material/TextField'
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
      <Stack spacing={2} sx={{ maxWidth: 480 }}>
        <TextField
          label="部内あだ名"
          fullWidth
          value={displayName}
          helperText={DISPLAY_NAME_HELP}
          onChange={(e) => setDisplayName(e.target.value)}
          slotProps={{
            htmlInput: {
              required: true,
              maxLength: DISPLAY_NAME_MAX_LENGTH,
              pattern: DISPLAY_NAME_PATTERN,
              title: DISPLAY_NAME_HELP,
            },
          }}
        />
        <TextField
          label="大学"
          fullWidth
          value={university}
          onChange={(e) => setUniversity(e.target.value)}
          slotProps={{ htmlInput: { required: true } }}
        />
        <TextField
          label="学部"
          fullWidth
          value={faculty}
          onChange={(e) => setFaculty(e.target.value)}
          slotProps={{ htmlInput: { required: true } }}
        />
        <TextField
          select
          label="学年"
          fullWidth
          value={grade}
          onChange={(e) => setGrade(e.target.value as Grade)}
          slotProps={{
            // native にして、プルダウンの操作・テストを素の select と同じに保つ
            select: { native: true },
            inputLabel: { shrink: true },
            htmlInput: { required: true },
          }}
        >
          <option value="" disabled>
            選択してください
          </option>
          {GRADE_OPTIONS.map((o) => (
            <option key={o.value} value={o.value}>
              {o.label}
            </option>
          ))}
        </TextField>
        <Button type="submit" variant="contained" size="large" disabled={isSubmitting}>
          {isSubmitting ? '送信中...' : '登録する'}
        </Button>
      </Stack>
    </form>
  )
}
