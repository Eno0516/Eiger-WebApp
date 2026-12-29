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
  // 変更に成功したら true を返す（入力を閉じる合図）。失敗時は false を返し、入力は開いたままにする。
  onReschedule: (reservationId: string, start: Date, end: Date) => Promise<boolean> | void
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

const isPast = (r: Reservation) => r.status === 'returned' || r.status === 'cancelled'
const byStart = (a: Reservation, b: Reservation) => new Date(a.start).getTime() - new Date(b.start).getTime()

// これからの予約は、利用中を先に、次に開始の早い順。過去の予約は、新しいものから順。
const splitReservations = (all: Reservation[]) => {
  const current = all.filter((r) => !isPast(r))
  const inUse = current.filter((r) => r.status === 'in_use').sort(byStart)
  const reserved = current.filter((r) => r.status !== 'in_use').sort(byStart)
  const past = all.filter(isPast).sort((a, b) => byStart(b, a))
  return { current: [...inUse, ...reserved], past }
}

// 自分の予約の一覧と、状態に応じた操作（利用開始・日時の変更・キャンセル・返却）。表示専用で、操作は props で受け取る。
// 過去の予約（返却済み・キャンセル済み）はまとめて閉じておき、開くと見える。
export function MyReservations({ cars, reservations, onCancel, onReschedule, onStart, onReturn, error }: Props) {
  const [showPast, setShowPast] = useState(false)
  const carName = (id: string) => cars.find((c) => c.id === id)?.name ?? '（不明な車）'
  const { current, past } = splitReservations(reservations)

  const renderItem = (r: Reservation) => (
    <ListItem key={r.id} disableGutters divider sx={{ display: 'block' }}>
      <Typography>
        {carName(r.carId)}{'\u3000'}{fmt(r.start)} – {fmt(r.end)}
      </Typography>
      <Typography variant="caption" color="text.secondary" display="block">
        {STATUS_LABEL[r.status]}
      </Typography>
      {r.status === 'reserved' && (
        <Stack direction="row" spacing={1} useFlexGap sx={{ mt: 1, flexWrap: 'wrap' }}>
          <Button size="small" variant="contained" onClick={() => onStart(r.id)}>
            利用開始
          </Button>
          <RescheduleForm reservation={r} onSubmit={(start, end) => onReschedule(r.id, start, end)} />
          <Button size="small" color="inherit" onClick={() => onCancel(r.id)}>
            キャンセル
          </Button>
        </Stack>
      )}
      {r.status === 'in_use' && <ReturnForm onSubmit={(input) => onReturn(r.id, input)} />}
    </ListItem>
  )

  return (
    <Stack spacing={1}>
      <Typography variant="h6" component="h2">
        自分の予約
      </Typography>
      {error && <Alert severity="error">{error}</Alert>}
      {reservations.length === 0 && <Typography color="text.secondary">予約はありません</Typography>}
      {current.length > 0 && <List disablePadding>{current.map(renderItem)}</List>}
      {past.length > 0 && (
        <>
          <Button size="small" color="inherit" sx={{ alignSelf: 'flex-start' }} onClick={() => setShowPast((v) => !v)}>
            {showPast ? '過去の予約を閉じる' : `過去の予約（${past.length}件）を表示`}
          </Button>
          {showPast && <List disablePadding>{past.map(renderItem)}</List>}
        </>
      )}
    </Stack>
  )
}

const pad2 = (n: number) => String(n).padStart(2, '0')
// datetime-local の入力に入れる値（端末のローカル時刻、YYYY-MM-DDTHH:mm）。
const toLocalInput = (iso: string) => {
  const d = new Date(iso)
  return `${d.getFullYear()}-${pad2(d.getMonth() + 1)}-${pad2(d.getDate())}T${pad2(d.getHours())}:${pad2(d.getMinutes())}`
}

// 予約済みの予約の日時の変更。今の日時を初期値にして、開始・終了を直す。
function RescheduleForm({
  reservation,
  onSubmit,
}: {
  reservation: Reservation
  onSubmit: (start: Date, end: Date) => Promise<boolean> | void
}) {
  const [open, setOpen] = useState(false)
  const [start, setStart] = useState(() => toLocalInput(reservation.start))
  const [end, setEnd] = useState(() => toLocalInput(reservation.end))
  const [validation, setValidation] = useState<string | null>(null)

  if (!open) {
    return (
      <Button
        size="small"
        onClick={() => {
          // 開くたびに最新の予約の日時から入れ直す（前回の入力が残らないように）
          setStart(toLocalInput(reservation.start))
          setEnd(toLocalInput(reservation.end))
          setOpen(true)
        }}
      >
        日時を変更
      </Button>
    )
  }

  const handleSubmit = async (e: FormEvent) => {
    e.preventDefault()
    if (!start || !end) return
    const startAt = new Date(start)
    const endAt = new Date(end)
    if (endAt <= startAt) {
      setValidation('終了は開始より後の時刻にしてください')
      return
    }
    setValidation(null)
    if ((await onSubmit(startAt, endAt)) === true) setOpen(false)
  }

  return (
    <Stack component="form" spacing={1.5} onSubmit={handleSubmit} noValidate sx={{ width: '100%' }}>
      {validation && <Alert severity="error">{validation}</Alert>}
      <TextField label="変更後の開始" type="datetime-local" size="small" value={start} onChange={(e) => setStart(e.target.value)} InputLabelProps={{ shrink: true }} />
      <TextField label="変更後の終了" type="datetime-local" size="small" value={end} onChange={(e) => setEnd(e.target.value)} InputLabelProps={{ shrink: true }} />
      <Button type="submit" variant="contained" size="small">
        変更を確定する
      </Button>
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
