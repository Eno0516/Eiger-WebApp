import { useState, type FormEvent } from 'react'
import Alert from '@mui/material/Alert'
import Button from '@mui/material/Button'
import List from '@mui/material/List'
import ListItem from '@mui/material/ListItem'
import Stack from '@mui/material/Stack'
import TextField from '@mui/material/TextField'
import Typography from '@mui/material/Typography'

import type { Car, Reservation, ReservationStatus, ReturnInput } from '../types'

type Props = {
  cars: Car[]
  reservations: Reservation[]
  onCancel: (reservationId: string) => void
  onStart: (reservationId: string) => void
  onReturn: (reservationId: string, input: ReturnInput) => void
  error?: string | null
}

const STATUS_LABEL: Record<ReservationStatus, string> = {
  reserved: '予約済み',
  in_use: '利用中',
  returned: '返却済み',
  cancelled: 'キャンセル済み',
}

const fmt = (iso: string) => {
  const d = new Date(iso)
  const pad = (n: number) => String(n).padStart(2, '0')
  return `${d.getMonth() + 1}/${d.getDate()} ${pad(d.getHours())}:${pad(d.getMinutes())}`
}

// 自分の予約の一覧と、状態に応じた操作（利用開始・キャンセル・返却）。表示専用で、操作は props で受け取る。
export function MyReservations({ cars, reservations, onCancel, onStart, onReturn, error }: Props) {
  const carName = (id: string) => cars.find((c) => c.id === id)?.name ?? '（不明な車）'

  return (
    <Stack spacing={1}>
      <Typography variant="h6" component="h2">
        自分の予約
      </Typography>
      {error && <Alert severity="error">{error}</Alert>}
      {reservations.length === 0 ? (
        <Typography color="text.secondary">予約はありません</Typography>
      ) : (
        <List disablePadding>
          {reservations.map((r) => (
            <ListItem key={r.id} disableGutters divider sx={{ display: 'block' }}>
              <Typography>
                {carName(r.carId)}　{fmt(r.start)} – {fmt(r.end)}
              </Typography>
              <Typography variant="caption" color="text.secondary" display="block">
                {STATUS_LABEL[r.status]}
              </Typography>
              {r.status === 'reserved' && (
                <Stack direction="row" spacing={1} sx={{ mt: 1 }}>
                  <Button size="small" variant="contained" onClick={() => onStart(r.id)}>
                    利用開始
                  </Button>
                  <Button size="small" color="inherit" onClick={() => onCancel(r.id)}>
                    キャンセル
                  </Button>
                </Stack>
              )}
              {r.status === 'in_use' && <ReturnForm onSubmit={(input) => onReturn(r.id, input)} />}
            </ListItem>
          ))}
        </List>
      )}
    </Stack>
  )
}

// 返却の入力。走行距離は必須、駐車位置のリンクは任意。
function ReturnForm({ onSubmit }: { onSubmit: (input: ReturnInput) => void }) {
  const [open, setOpen] = useState(false)
  const [distance, setDistance] = useState('')
  const [note, setNote] = useState('')
  const [parkingLink, setParkingLink] = useState('')
  const [validation, setValidation] = useState<string | null>(null)

  if (!open) {
    return (
      <Button size="small" variant="contained" sx={{ mt: 1 }} onClick={() => setOpen(true)}>
        返却する
      </Button>
    )
  }

  const handleSubmit = (e: FormEvent) => {
    e.preventDefault()
    const km = Number(distance)
    if (distance.trim() === '' || !Number.isInteger(km) || km < 0) {
      setValidation('走行距離は 0 以上の整数で入力してください')
      return
    }
    setValidation(null)
    const input: ReturnInput = { distanceKm: km, note }
    if (parkingLink.trim() !== '') input.parkingLink = parkingLink.trim()
    onSubmit(input)
  }

  return (
    <Stack component="form" spacing={1.5} onSubmit={handleSubmit} noValidate sx={{ mt: 1 }}>
      {validation && <Alert severity="error">{validation}</Alert>}
      <TextField label="走行距離（km）" size="small" type="number" value={distance} onChange={(e) => setDistance(e.target.value)} />
      <TextField label="メモ" size="small" value={note} onChange={(e) => setNote(e.target.value)} />
      <TextField
        label="駐車位置のリンク（任意）"
        size="small"
        value={parkingLink}
        onChange={(e) => setParkingLink(e.target.value)}
      />
      <Button type="submit" variant="contained">
        返却を確定する
      </Button>
    </Stack>
  )
}
