import List from '@mui/material/List'
import ListItem from '@mui/material/ListItem'
import Typography from '@mui/material/Typography'

import type { Participant } from '../types'

// 確定メンバー(参加可の人)の一覧(表示専用)。申込者の全体から、参加可の人だけを、申し込んだ順に出す。
export function ConfirmedMembers({ participants }: { participants: Participant[] }) {
  const members = participants.filter((p) => p.status === 'confirmed')
  if (members.length === 0) return <Typography color="text.secondary">確定メンバーはいません</Typography>
  return (
    <List aria-label="確定メンバー" dense disablePadding>
      {members.map((p) => (
        <ListItem key={p.userId}>{p.nickname}</ListItem>
      ))}
    </List>
  )
}
