import { useState, type FormEvent } from 'react'
import Alert from '@mui/material/Alert'
import Button from '@mui/material/Button'
import Stack from '@mui/material/Stack'
import TextField from '@mui/material/TextField'

import type { CreateEventInput } from '../types'

type Props = {
  isSubmitting: boolean
  error?: string | null
  onSubmit: (input: CreateEventInput) => void
}

const EMPTY: CreateEventInput = { title: '', date: '', description: '', participantNotes: '', lineGroupUrl: '' }

// イベントの作成フォーム(表示専用)。
export function EventForm({ isSubmitting, error, onSubmit }: Props) {
  const [values, setValues] = useState<CreateEventInput>(EMPTY)
  const [invalid, setInvalid] = useState(false)
  const set = (key: keyof CreateEventInput) => (e: { target: { value: string } }) =>
    setValues((v) => ({ ...v, [key]: e.target.value }))

  const submit = (e: FormEvent) => {
    e.preventDefault()
    if (values.title.trim() === '' || values.date === '') {
      setInvalid(true)
      return
    }
    setInvalid(false)
    onSubmit(values)
  }

  return (
    <form onSubmit={submit} noValidate>
      <Stack spacing={2}>
        <TextField label="タイトル" value={values.title} onChange={set('title')} />
        <TextField label="開催日" type="date" value={values.date} onChange={set('date')} InputLabelProps={{ shrink: true }} />
        <TextField label="告知" helperText="サークルのメンバー全員に見えます" value={values.description} onChange={set('description')} multiline minRows={2} />
        <TextField label="参加者向けの案内" helperText="参加可になった人にだけ見えます(集合場所・持ち物など)" value={values.participantNotes} onChange={set('participantNotes')} multiline minRows={2} />
        <TextField label="LINE グループの URL" helperText="参加可になった人にだけ見えます(任意)" value={values.lineGroupUrl} onChange={set('lineGroupUrl')} />
        {invalid && <Alert severity="warning">タイトルと開催日を入力してください</Alert>}
        {error && <Alert severity="error">{error}</Alert>}
        <Button type="submit" variant="contained" disabled={isSubmitting}>
          作成する
        </Button>
      </Stack>
    </form>
  )
}
