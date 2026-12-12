import { useState } from 'react'
import Button from '@mui/material/Button'
import Stack from '@mui/material/Stack'
import TextField from '@mui/material/TextField'
import Typography from '@mui/material/Typography'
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
      <Stack spacing={2} sx={{ maxWidth: 480 }}>
        <Typography variant="body2" color="text.secondary">
          本名と学籍番号は、このサークルの名簿作成・連絡のためにのみ使い、サークルの管理者だけが見られます。
        </Typography>
        <TextField
          label="本名"
          fullWidth
          value={realName}
          onChange={(e) => setRealName(e.target.value)}
          slotProps={{ htmlInput: { required: true } }}
        />
        <TextField
          label="学籍番号"
          fullWidth
          value={studentId}
          onChange={(e) => setStudentId(e.target.value)}
          slotProps={{ htmlInput: { required: true } }}
        />
        <Button type="submit" variant="contained" size="large" disabled={isSubmitting}>
          {isSubmitting ? '送信中...' : '申請する'}
        </Button>
      </Stack>
    </form>
  )
}
