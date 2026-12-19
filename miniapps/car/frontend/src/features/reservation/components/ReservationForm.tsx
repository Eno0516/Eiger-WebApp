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
  // 直前の予約が、先に入っている予約と重なって断られたとき true。キャンセル待ちの申請ボタンを出す。
  canWaitlist?: boolean
  onWaitlist?: (input: ReservationInput) => void
  // 成功の知らせ（キャンセル待ちを申請できた、など）。
  notice?: string | null
}

type Fields = { carId: string; start: string; end: string }

// 予約の入力フォーム。表示専用で、送信の中身は onSubmit / onWaitlist に渡す。
export function ReservationForm({ cars, onSubmit, isSubmitting, error, canWaitlist, onWaitlist, notice }: Props) {
  const [carId, setCarId] = useState(cars.find((c) => c.available)?.id ?? '')
  const [start, setStart] = useState('')
  const [end, setEnd] = useState('')
  const [validation, setValidation] = useState<string | null>(null)
  // 最後に予約を試した入力。キャンセル待ちは、断られたのと同じ車・時間帯に対してだけ申請できる。
  const [submitted, setSubmitted] = useState<Fields | null>(null)

  const toInput = (): ReservationInput | null => {
    if (!carId || !start || !end) return null
    const startAt = new Date(start)
    const endAt = new Date(end)
    if (endAt <= startAt) {
      setValidation('終了は開始より後の時刻にしてください')
      return null
    }
    setValidation(null)
    return { carId, start: startAt, end: endAt }
  }

  const handleSubmit = (e: FormEvent) => {
    e.preventDefault()
    const input = toInput()
    if (!input) return
    setSubmitted({ carId, start, end })
    onSubmit(input)
  }

  const handleWaitlist = () => {
    const input = toInput()
    if (input) onWaitlist?.(input)
  }

  const unchanged = submitted !== null && submitted.carId === carId && submitted.start === start && submitted.end === end
  const showWaitlist = Boolean(canWaitlist && onWaitlist && unchanged)
  const message = validation ?? error

  return (
    <Stack component="form" spacing={2} onSubmit={handleSubmit} noValidate>
      {message && <Alert severity="error">{message}</Alert>}
      {!message && notice && <Alert severity="success">{notice}</Alert>}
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
      {showWaitlist && (
        <Button type="button" variant="outlined" disabled={isSubmitting} onClick={handleWaitlist}>
          キャンセル待ちを申請
        </Button>
      )}
    </Stack>
  )
}
