import Button from '@mui/material/Button'
import List from '@mui/material/List'
import ListItem from '@mui/material/ListItem'
import Stack from '@mui/material/Stack'
import Typography from '@mui/material/Typography'

import type { Car, WaitlistEntry } from '../types'

type Props = {
  cars: Car[]
  entries: WaitlistEntry[]
  onWithdraw: (waitlistId: string) => void
}

const fmt = (iso: string) => {
  const d = new Date(iso)
  const pad = (n: number) => String(n).padStart(2, '0')
  return `${d.getMonth() + 1}/${d.getDate()} ${pad(d.getHours())}:${pad(d.getMinutes())}`
}

// 自分のキャンセル待ちの一覧と、取り消し。表示専用で、操作は props で受け取る。
export function MyWaitlist({ cars, entries, onWithdraw }: Props) {
  const carName = (id: string) => cars.find((c) => c.id === id)?.name ?? '（不明な車）'

  return (
    <Stack spacing={1}>
      <Typography variant="h6" component="h2">
        自分のキャンセル待ち
      </Typography>
      {entries.length === 0 ? (
        <Typography color="text.secondary">キャンセル待ちはありません</Typography>
      ) : (
        <List disablePadding>
          {entries.map((w) => (
            <ListItem key={w.id} disableGutters divider sx={{ display: 'block' }}>
              <Typography>
                {carName(w.carId)}{'　'}{fmt(w.start)} – {fmt(w.end)}
              </Typography>
              <Typography variant="caption" color="text.secondary" display="block">
                空きが出たら LINE でお知らせします
              </Typography>
              <Button size="small" color="inherit" sx={{ mt: 1 }} onClick={() => onWithdraw(w.id)}>
                取り消す
              </Button>
            </ListItem>
          ))}
        </List>
      )}
    </Stack>
  )
}
