import List from '@mui/material/List'
import ListItem from '@mui/material/ListItem'
import ListItemText from '@mui/material/ListItemText'

import type { Question } from '../types'

const KIND_LABELS = { text: '自由入力', single_select: '単一選択', multi_select: '複数選択' } as const

// 質問の読み取り専用の表示(申込が入って、変更できないとき用)。
export function QuestionsView({ questions }: { questions: Question[] }) {
  return (
    <List aria-label="質問" dense disablePadding>
      {questions.map((q) => (
        <ListItem key={q.id}>
          <ListItemText
            primary={`${q.label}${q.required ? '(必須)' : ''}`}
            secondary={[KIND_LABELS[q.kind], ...q.options].join(' / ')}
          />
        </ListItem>
      ))}
    </List>
  )
}
