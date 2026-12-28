import { useEffect, useMemo, useState } from 'react'

import { createEventApi, errorMessage } from '../api/eventApi'
import type { EventHttpClient, QuestionDraft } from '../types'

// サークルの標準の質問を取得し、保存(置き換え)を提供する。enabled が false(管理者でない)の間は、何も取得しない。
// questions は、取得が終わるまで null。
export function useDefaultQuestions(circleId: string, client: EventHttpClient, enabled: boolean) {
  const api = useMemo(() => createEventApi(client), [client])
  const [questions, setQuestions] = useState<QuestionDraft[] | null>(null)
  const [loadError, setLoadError] = useState<string | null>(null)
  const [saveError, setSaveError] = useState<string | null>(null)
  const [isSaving, setIsSaving] = useState(false)
  const [saved, setSaved] = useState(false)

  useEffect(() => {
    if (!enabled) return
    api
      .getDefaultQuestions(circleId)
      .then((q) => {
        setQuestions(q)
        setLoadError(null)
      })
      .catch(() => setLoadError('標準の質問を読み込めませんでした。時間をおいて再度お試しください。'))
  }, [api, circleId, enabled])

  const save = async (next: QuestionDraft[]) => {
    setIsSaving(true)
    setSaveError(null)
    setSaved(false)
    try {
      await api.setDefaultQuestions(circleId, next)
      setQuestions(next)
      setSaved(true)
    } catch (e) {
      setSaveError(errorMessage(e))
    } finally {
      setIsSaving(false)
    }
  }

  return { questions, loadError, saveError, isSaving, saved, save }
}
