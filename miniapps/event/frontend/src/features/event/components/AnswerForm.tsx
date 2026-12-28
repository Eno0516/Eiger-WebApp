import { useState, type FormEvent } from 'react'
import Alert from '@mui/material/Alert'
import Button from '@mui/material/Button'
import Checkbox from '@mui/material/Checkbox'
import FormControlLabel from '@mui/material/FormControlLabel'
import FormGroup from '@mui/material/FormGroup'
import FormLabel from '@mui/material/FormLabel'
import Radio from '@mui/material/Radio'
import RadioGroup from '@mui/material/RadioGroup'
import Stack from '@mui/material/Stack'
import TextField from '@mui/material/TextField'

import type { Answers, Question } from '../types'

type Props = {
  questions: Question[]
  /** 入力の初期値(申込済みなら、自分の回答)。 */
  initialAnswers: Answers
  submitLabel: string
  isSubmitting: boolean
  error?: string | null
  onSubmit: (answers: Answers) => void
}

// 質問への回答フォーム(表示専用)。必須の質問に答えていなければ、送らずにその旨を出す。
export function AnswerForm({ questions, initialAnswers, submitLabel, isSubmitting, error, onSubmit }: Props) {
  const [answers, setAnswers] = useState<Answers>(initialAnswers)
  const [missing, setMissing] = useState(false)
  const set = (id: string, values: string[]) => setAnswers((a) => ({ ...a, [id]: values }))

  const submit = (e: FormEvent) => {
    e.preventDefault()
    // 空の回答は「答えていない」として、送らない。
    const filled: Answers = {}
    for (const q of questions) {
      const values = (answers[q.id] ?? []).map((v) => v.trim()).filter((v) => v !== '')
      if (values.length > 0) filled[q.id] = values
    }
    if (questions.some((q) => q.required && !filled[q.id])) {
      setMissing(true)
      return
    }
    setMissing(false)
    onSubmit(filled)
  }

  return (
    <form onSubmit={submit} noValidate>
      <Stack spacing={2}>
        {questions.map((q) => {
          const label = q.required ? `${q.label}(必須)` : q.label
          const current = answers[q.id] ?? []
          if (q.kind === 'text') {
            return <TextField key={q.id} label={label} value={current[0] ?? ''} onChange={(e) => set(q.id, [e.target.value])} />
          }
          if (q.kind === 'single_select') {
            return (
              <div key={q.id} role="group" aria-label={label}>
                <FormLabel>{label}</FormLabel>
                <RadioGroup value={current[0] ?? ''} onChange={(e) => set(q.id, [e.target.value])}>
                  {q.options.map((o) => (
                    <FormControlLabel key={o} value={o} control={<Radio />} label={o} />
                  ))}
                </RadioGroup>
              </div>
            )
          }
          return (
            <div key={q.id} role="group" aria-label={label}>
              <FormLabel>{label}</FormLabel>
              <FormGroup>
                {q.options.map((o) => (
                  <FormControlLabel
                    key={o}
                    label={o}
                    control={
                      <Checkbox
                        checked={current.includes(o)}
                        onChange={(e) => set(q.id, e.target.checked ? [...current, o] : current.filter((v) => v !== o))}
                      />
                    }
                  />
                ))}
              </FormGroup>
            </div>
          )
        })}
        {missing && <Alert severity="warning">必須の質問に答えてください</Alert>}
        {error && <Alert severity="error">{error}</Alert>}
        <Button type="submit" variant="contained" disabled={isSubmitting}>
          {submitLabel}
        </Button>
      </Stack>
    </form>
  )
}
