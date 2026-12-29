import List from '@mui/material/List'
import ListItem from '@mui/material/ListItem'
import Link from '@mui/material/Link'
import ListItemText from '@mui/material/ListItemText'
import Typography from '@mui/material/Typography'

import type { EventSummary } from '../types'

type Props = { events: EventSummary[]; /** 管理者向けに、各イベントの管理ページへのリンクを出す。 */ showManage?: boolean }

// 2026-12-24 → 2026/12/24
function formatDate(date: string): string {
  return date.replace(/-/g, '/')
}

// イベントの一覧(表示専用)。
export function EventList({ events, showManage = false }: Props) {
  if (events.length === 0) return <Typography color="text.secondary">まだイベントがありません</Typography>
  return (
    <List disablePadding>
      {events.map((e) => (
        <ListItem key={e.id} divider secondaryAction={showManage ? <Link href={`/events/${e.id}/manage`}>管理</Link> : undefined}>
          <ListItemText primary={<Link href={`/events/${e.id}`}>{e.title}</Link>} secondary={[formatDate(e.date), e.description].filter(Boolean).join(' ')} />
        </ListItem>
      ))}
    </List>
  )
}
