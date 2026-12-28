import { useState } from 'react'
import Alert from '@mui/material/Alert'
import Button from '@mui/material/Button'
import Checkbox from '@mui/material/Checkbox'
import FormControlLabel from '@mui/material/FormControlLabel'
import Stack from '@mui/material/Stack'
import TextField from '@mui/material/TextField'

import type { QuestionDraft, QuestionKind } from '../types'

type Props = {
  questions: QuestionDraft[]
  isSaving: boolean
  error?: string | null
  onSave: (questions: QuestionDraft[]) => void
}

// 編集中の 1 件。選択肢は、画面では「1 行に 1 つ」の文字列で持つ。
type Row = { label: string; kind: QuestionKind; options: string; required: boolean }

const KIND_LABELS: Record<QuestionKind, string> = {
  text: '自由入力',
  single_select: '単一選択',
  multi_select: '複数選択',
}

const toRow = (q: QuestionDraft): Row => ({ label: q.label, kind: q.kind, options: q.options.join('\n'), required: q.required })

// 自由入力は選択肢を持たない。選択式は、空行を取り除く。
const toDraft = (r: Row): QuestionDraft => ({
  label: r.label,
  kind: r.kind,
  options: r.kind === 'text' ? [] : r.options.split('\n').map((o) => o.trim()).filter((o) => o !== ''),
  required: r.required,
})

// 質問の設定(表示専用)。追加・削除・種類の変更をして、保存で onSave に渡す。
export function QuestionsEditor({ questions, isSaving, error, onSave }: Props) {
  const [rows, setRows] = useState<Row[]>(() => questions.map(toRow))
  const update = (i: number, patch: Partial<Row>) => setRows((rs) => rs.map((r, j) => (j === i ? { ...r, ...patch } : r)))

  return (
    <Stack spacing={2}>
      {rows.map((row, i) => (
        <Stack key={i} component="fieldset" role="group" aria-label={`質問 ${i + 1}`} spacing={1} sx={{ border: 1, borderColor: 'divider', p: 2 }}>
          <TextField label="文言" value={row.label} onChange={(e) => update(i, { label: e.target.value })} />
          <TextField label="種類" select SelectProps={{ native: true }} value={row.kind} onChange={(e) => update(i, { kind: e.target.value as QuestionKind })}>
            {(Object.keys(KIND_LABELS) as QuestionKind[]).map((k) => (
              <option key={k} value={k}>
                {KIND_LABELS[k]}
              </option>
            ))}
          </TextField>
          {row.kind !== 'text' && (
            <TextField label="選択肢(1 行に 1 つ)" value={row.options} onChange={(e) => update(i, { options: e.target.value })} multiline minRows={2} />
          )}
          <FormControlLabel control={<Checkbox checked={row.required} onChange={(e) => update(i, { required: e.target.checked })} />} label="必須" />
          <Button color="error" onClick={() => setRows((rs) => rs.filter((_, j) => j !== i))}>
            削除
          </Button>
        </Stack>
      ))}
      <Button onClick={() => setRows((rs) => [...rs, { label: '', kind: 'text', options: '', required: false }])}>質問を追加</Button>
      {error && <Alert severity="error">{error}</Alert>}
      <Button variant="contained" disabled={isSaving} onClick={() => onSave(rows.map(toDraft))}>
        保存する
      </Button>
    </Stack>
  )
}
