import { useState } from 'react'
import type { CreateCircleInput } from '../types'

type Props = {
  onSubmit: (input: CreateCircleInput) => void
  isSubmitting: boolean
}

// サークル作成フォーム（system_admin のみ表示）。
// 必須: name / 任意: description, applicationFormUrl, spreadsheetId
export function CreateCircleForm({ onSubmit, isSubmitting }: Props) {
  const [name, setName] = useState('')
  const [description, setDescription] = useState('')
  const [applicationFormUrl, setApplicationFormUrl] = useState('')
  const [spreadsheetId, setSpreadsheetId] = useState('')
  const [nameError, setNameError] = useState<string | undefined>()

  const handleSubmit = (e: React.FormEvent) => {
    e.preventDefault()
    if (!name.trim()) {
      setNameError('サークル名は必須です')
      return
    }
    setNameError(undefined)
    onSubmit({ name, description, applicationFormUrl, spreadsheetId })
  }

  return (
    <form onSubmit={handleSubmit}>
      <div>
        <label htmlFor="name">サークル名 *</label>
        <input
          id="name"
          type="text"
          value={name}
          onChange={(e) => setName(e.target.value)}
        />
        {nameError && <span>{nameError}</span>}
      </div>
      <div>
        <label htmlFor="description">説明</label>
        <input
          id="description"
          type="text"
          value={description}
          onChange={(e) => setDescription(e.target.value)}
        />
      </div>
      <div>
        <label htmlFor="applicationFormUrl">アプリ URL</label>
        <input
          id="applicationFormUrl"
          type="text"
          value={applicationFormUrl}
          onChange={(e) => setApplicationFormUrl(e.target.value)}
        />
      </div>
      <div>
        <label htmlFor="spreadsheetId">Spreadsheet ID</label>
        <input
          id="spreadsheetId"
          type="text"
          value={spreadsheetId}
          onChange={(e) => setSpreadsheetId(e.target.value)}
        />
      </div>
      <button type="submit" disabled={isSubmitting}>
        作成
      </button>
    </form>
  )
}
