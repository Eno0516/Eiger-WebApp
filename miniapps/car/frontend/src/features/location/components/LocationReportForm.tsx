import { useState, type FormEvent } from 'react'
import Alert from '@mui/material/Alert'
import Button from '@mui/material/Button'
import Stack from '@mui/material/Stack'
import TextField from '@mui/material/TextField'
import Typography from '@mui/material/Typography'

type Props = {
  carName: string
  onSubmit: (input: { link: string; note: string }) => void
  error?: string | null
  isSubmitting?: boolean
}

// 利用中の車の位置を、Google マップの共有リンクとメモで申告する入力。表示専用で、送信は props で受け取る。
export function LocationReportForm({ carName, onSubmit, error, isSubmitting }: Props) {
  const [link, setLink] = useState('')
  const [note, setNote] = useState('')
  const [validation, setValidation] = useState<string | null>(null)

  const handleSubmit = (e: FormEvent) => {
    e.preventDefault()
    if (link.trim() === '') {
      setValidation('地図のリンクを入力してください')
      return
    }
    setValidation(null)
    onSubmit({ link: link.trim(), note })
  }

  const message = validation ?? error

  return (
    <Stack component="form" spacing={1.5} onSubmit={handleSubmit} noValidate>
      <Typography>{carName}</Typography>
      {message && <Alert severity="error">{message}</Alert>}
      <TextField label="Google マップのリンク" size="small" value={link} onChange={(e) => setLink(e.target.value)} />
      <TextField label="メモ" size="small" value={note} onChange={(e) => setNote(e.target.value)} />
      <Button type="submit" variant="contained" disabled={isSubmitting}>
        位置を共有する
      </Button>
    </Stack>
  )
}
