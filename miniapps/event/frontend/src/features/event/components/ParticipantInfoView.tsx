import Button from '@mui/material/Button'
import List from '@mui/material/List'
import ListItem from '@mui/material/ListItem'
import Stack from '@mui/material/Stack'
import Typography from '@mui/material/Typography'

import type { ParticipantInfo } from '../types'

type Props = { info: ParticipantInfo }

// 参加可の人にだけ見せる内容(表示専用)。参加可かどうかの判断は、呼び出し側で行う。
export function ParticipantInfoView({ info }: Props) {
  return (
    <Stack spacing={1}>
      <Typography variant="h6" component="h2">
        参加者向けの案内
      </Typography>
      {info.notes && <Typography sx={{ whiteSpace: 'pre-wrap' }}>{info.notes}</Typography>}
      {info.lineGroupUrl && (
        <Button href={info.lineGroupUrl} target="_blank" rel="noopener noreferrer" variant="outlined">
          LINE グループに参加する
        </Button>
      )}
      <Typography variant="subtitle1" component="h3">
        参加者
      </Typography>
      <List aria-label="参加者" dense disablePadding>
        {info.participants.map((name, i) => (
          <ListItem key={i}>{name}</ListItem>
        ))}
      </List>
    </Stack>
  )
}
