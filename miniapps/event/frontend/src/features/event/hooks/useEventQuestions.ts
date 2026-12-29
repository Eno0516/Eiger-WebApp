import { useCallback, useEffect, useMemo, useState } from 'react'

import { createEventApi, errorMessage } from '../api/eventApi'
import type { EventHttpClient, Question, QuestionDraft } from '../types'

// イベントの質問(管理者が編集する)を取得し、保存(置き換え)を提供する。questions は、取得が終わるまで null。
export function useEventQuestions(eventId: string, client: EventHttpClient) {
  const api = useMemo(() => createEventApi(client), [client])
  const [questions, setQuestions] = useState<Question[] | null>(null)
  const [loadError, setLoadError] = useState<string | null>(null)
  const [saveError, setSaveError] = useState<string | null>(null)
  const [isSaving, setIsSaving] = useState(false)
  const [saved, setSaved] = useState(false)

  const load = useCallback(async () => {
    try {
      setQuestions(await api.getQuestions(eventId))
      setLoadError(null)
    } catch {
      setLoadError('質問を読み込めませんでした。時間をおいて再度お試しください。')
    }
  }, [api, eventId])

  useEffect(() => {
    void load()
  }, [load])

  const save = async (next: QuestionDraft[]) => {
    setIsSaving(true)
    setSaveError(null)
    setSaved(false)
    try {
      await api.setQuestions(eventId, next)
      setSaved(true)
      await load()
    } catch (e) {
      setSaveError(errorMessage(e))
    } finally {
      setIsSaving(false)
    }
  }

  return { questions, loadError, saveError, isSaving, saved, save }
}
