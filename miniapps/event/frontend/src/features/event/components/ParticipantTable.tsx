import Button from '@mui/material/Button'
import Checkbox from '@mui/material/Checkbox'
import FormControlLabel from '@mui/material/FormControlLabel'
import List from '@mui/material/List'
import ListItem from '@mui/material/ListItem'
import Stack from '@mui/material/Stack'
import Typography from '@mui/material/Typography'

import type { Participant, ParticipantStatus, Question } from '../types'

type Props = {
  participants: Participant[]
  questions: Question[]
  /** 選ばれている人の userId。 */
  selected: string[]
  isDeciding: boolean
  onToggle: (userId: string) => void
  onToggleAll: () => void
  onDecide: (status: Exclude<ParticipantStatus, 'applied'>) => void
}

const STATUS_LABELS: Record<ParticipantStatus, string> = { applied: '申込中', confirmed: '参加可', rejected: '見送り' }

// 回答を「質問: 回答」の並びにする。答えていない質問は出さない。
function answerLines(p: Participant, questions: Question[]): string[] {
  return questions.flatMap((q) => (p.answers[q.id]?.length ? [`${q.label}: ${p.answers[q.id].join('、')}`] : []))
}

// 申込者の一覧と、参加可・見送りの決定(表示専用)。選択の状態と決定の実行は、呼び出し側が持つ。
export function ParticipantTable({ participants, questions, selected, isDeciding, onToggle, onToggleAll, onDecide }: Props) {
  if (participants.length === 0) return <Typography color="text.secondary">まだ申込がありません</Typography>
  const none = selected.length === 0 || isDeciding
  return (
    <Stack spacing={1}>
      <Stack direction="row" spacing={1} alignItems="center" flexWrap="wrap">
        <FormControlLabel
          control={<Checkbox checked={selected.length === participants.length} onChange={onToggleAll} />}
          label="全員を選ぶ"
        />
        <Button variant="contained" disabled={none} onClick={() => onDecide('confirmed')}>
          参加可にする
        </Button>
        <Button variant="outlined" color="error" disabled={none} onClick={() => onDecide('rejected')}>
          見送りにする
        </Button>
      </Stack>
      <List aria-label="申込者" disablePadding>
        {participants.map((p) => (
          <ListItem key={p.userId} divider alignItems="flex-start">
            <Checkbox
              checked={selected.includes(p.userId)}
              onChange={() => onToggle(p.userId)}
              inputProps={{ 'aria-label': `${p.nickname}を選ぶ` }}
            />
            <Stack>
              <Typography>
                {p.nickname}
                <Typography component="span" color="text.secondary" sx={{ ml: 1 }}>
                  {STATUS_LABELS[p.status]}
                </Typography>
              </Typography>
              {answerLines(p, questions).map((line) => (
                <Typography key={line} variant="body2" color="text.secondary">
                  {line}
                </Typography>
              ))}
            </Stack>
          </ListItem>
        ))}
      </List>
    </Stack>
  )
}
