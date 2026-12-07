import { useState } from 'react'
import type { CreateEventInput } from '../types'

type Props = {
  onSubmit: (input: CreateEventInput) => void
  isSubmitting: boolean
}

// イベント作成フォーム。title・date は必須。
// formId は既存フォームから選択、liffUrl・lineGroupUrl は任意テキスト入力。
export function CreateEventForm({ onSubmit, isSubmitting }: Props) {
  const [title, setTitle] = useState('')
  const [date, setDate] = useState('')
  const [description, setDescription] = useState('')
  const [liffUrl, setLiffUrl] = useState('')
  const [lineGroupUrl, setLineGroupUrl] = useState('')
  const [errors, setErrors] = useState<{ title?: string; date?: string }>({})

  const validate = () => {
    const newErrors: { title?: string; date?: string } = {}
    if (!title.trim()) newErrors.title = 'タイトルは必須です'
    if (!date.trim()) newErrors.date = '日付は必須です'
    return newErrors
  }

  const handleSubmit = (e: React.FormEvent) => {
    e.preventDefault()
    const newErrors = validate()
    if (Object.keys(newErrors).length > 0) {
      setErrors(newErrors)
      return
    }
    onSubmit({
      title,
      date,
      description,
      formId: null,
      liffUrl,
      lineGroupUrl,
    })
  }

  return (
    <form onSubmit={handleSubmit}>
      <div>
        <label htmlFor="title">タイトル *</label>
        <input
          id="title"
          type="text"
          value={title}
          onChange={(e) => setTitle(e.target.value)}
        />
        {errors.title && <span>{errors.title}</span>}
      </div>
      <div>
        <label htmlFor="date">日付 *</label>
        <input
          id="date"
          type="date"
          value={date}
          onChange={(e) => setDate(e.target.value)}
        />
        {errors.date && <span>{errors.date}</span>}
      </div>
      <div>
        <label htmlFor="description">説明</label>
        <textarea
          id="description"
          value={description}
          onChange={(e) => setDescription(e.target.value)}
        />
      </div>
      <div>
        <label htmlFor="liffUrl">LIFF URL</label>
        <input
          id="liffUrl"
          type="text"
          value={liffUrl}
          onChange={(e) => setLiffUrl(e.target.value)}
        />
      </div>
      <div>
        <label htmlFor="lineGroupUrl">LINE グループ URL</label>
        <input
          id="lineGroupUrl"
          type="text"
          value={lineGroupUrl}
          onChange={(e) => setLineGroupUrl(e.target.value)}
        />
      </div>
      <button type="submit" disabled={isSubmitting}>
        作成
      </button>
    </form>
  )
}
