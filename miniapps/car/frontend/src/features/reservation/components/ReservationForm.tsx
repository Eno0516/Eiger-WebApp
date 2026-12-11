import { useState, type FormEvent } from 'react'
import Alert from '@mui/material/Alert'
import Button from '@mui/material/Button'
import MenuItem from '@mui/material/MenuItem'
import Stack from '@mui/material/Stack'
import TextField from '@mui/material/TextField'

import type { Car } from '../types'

export type ReservationInput = { carId: string; start: Date; end: Date }

type Props = {
  cars: Car[]
  onSubmit: (input: ReservationInput) => void
  isSubmitting: boolean
  error?: string | null
}

// 予約の入力フォーム。表示専用で、送信の中身は onSubmit に渡す。
export function ReservationForm({ cars, onSubmit, isSubmitting, error }: Props) {
  const [carId, setCarId] = useState(cars.find((c) => c.available)?.id ?? '')
  const [start, setStart] = useState('')
  const [end, setEnd] = useState('')
  const [validation, setValidation] = useState<string | null>(null)

  const handleSubmit = (e: FormEvent) => {
    e.preventDefault()
    if (!carId || !start || !end) return
    const startAt = new Date(start)
    const endAt = new Date(end)
    if (endAt <= startAt) {
      setValidation('終了は開始より後の時刻にしてください')
      return
    }
    setValidation(null)
    onSubmit({ carId, start: startAt, end: endAt })
  }

  const message = validation ?? error

  return (
    <Stack component="form" spacing={2} onSubmit={handleSubmit} noValidate>
      {message && <Alert severity="error">{message}</Alert>}
      <TextField select label="車" size="small" value={carId} onChange={(e) => setCarId(e.target.value)}>
        {cars.map((c) => (
          <MenuItem key={c.id} value={c.id} disabled={!c.available}>
            {c.name}（{c.plateNumber}）
          </MenuItem>
        ))}
      </TextField>
      <TextField
        label="開始"
        type="datetime-local"
        size="small"
        value={start}
        onChange={(e) => setStart(e.target.value)}
        InputLabelProps={{ shrink: true }}
      />
      <TextField
        label="終了"
        type="datetime-local"
        size="small"
        value={end}
        onChange={(e) => setEnd(e.target.value)}
        InputLabelProps={{ shrink: true }}
      />
      <Button type="submit" variant="contained" disabled={isSubmitting}>
        予約する
      </Button>
    </Stack>
  )
}
