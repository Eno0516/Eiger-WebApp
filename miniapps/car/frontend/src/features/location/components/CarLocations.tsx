import Link from '@mui/material/Link'
import List from '@mui/material/List'
import ListItem from '@mui/material/ListItem'
import Stack from '@mui/material/Stack'
import Typography from '@mui/material/Typography'

import type { Car } from '../../reservation'
import type { LocationReport } from '../types'

type Props = {
  cars: Car[]
  /** 車 ID ごとの最新の申告。申告がない車は null（または未設定）。 */
  locations: Record<string, LocationReport | null | undefined>
}

const fmt = (iso: string) => {
  const d = new Date(iso)
  const pad = (n: number) => String(n).padStart(2, '0')
  return `${d.getMonth() + 1}/${d.getDate()} ${pad(d.getHours())}:${pad(d.getMinutes())}`
}

// 車ごとの最新の位置申告。地図は埋め込まず、リンクを新しいタブで開く。表示専用。
export function CarLocations({ cars, locations }: Props) {
  return (
    <Stack spacing={1}>
      <Typography variant="h6" component="h2">
        車の場所
      </Typography>
      <List disablePadding>
        {cars.map((c) => {
          const r = locations[c.id]
          return (
            <ListItem key={c.id} disableGutters divider sx={{ display: 'block' }}>
              <Typography>{c.name}</Typography>
              {r ? (
                <>
                  {r.note && <Typography>{r.note}</Typography>}
                  <Typography variant="caption" color="text.secondary" display="block">
                    {fmt(r.reportedAt)} に申告
                  </Typography>
                  <Link href={r.link} target="_blank" rel="noopener noreferrer">
                    地図を開く
                  </Link>
                </>
              ) : (
                <Typography variant="body2" color="text.secondary">
                  申告はありません
                </Typography>
              )}
            </ListItem>
          )
        })}
      </List>
    </Stack>
  )
}
