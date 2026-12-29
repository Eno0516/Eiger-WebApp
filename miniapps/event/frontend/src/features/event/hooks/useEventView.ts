import { useCallback, useEffect, useMemo, useState } from 'react'

import { createEventApi, errorMessage } from '../api/eventApi'
import type { Answers, EventHttpClient, EventView } from '../types'

// 読み込めなかった理由。画面の案内を分けるために使う。
export type LoadFailure = 'not_member' | 'not_found' | 'other'

function failureOf(e: unknown): LoadFailure {
  const code = (e as { code?: string } | null)?.code
  if (code === 'NOT_MEMBER') return 'not_member'
  if (code === 'NOT_FOUND') return 'not_found'
  return 'other'
}

// イベントページの内容(見る人の状態で変わる)を取得し、参加申込と回答の修正を提供する。
// 申込・修正に成功したら、内容を取り直す(状態が変わるため)。
export function useEventView(eventId: string, client: EventHttpClient) {
  const api = useMemo(() => createEventApi(client), [client])
  const [view, setView] = useState<EventView | null>(null)
  const [failure, setFailure] = useState<LoadFailure | null>(null)
  const [submitError, setSubmitError] = useState<string | null>(null)
  const [isSubmitting, setIsSubmitting] = useState(false)
  const [updated, setUpdated] = useState(false)

  const load = useCallback(async () => {
    try {
      setView(await api.getEvent(eventId))
      setFailure(null)
    } catch (e) {
      setView(null)
      setFailure(failureOf(e))
    }
  }, [api, eventId])

  useEffect(() => {
    void load()
  }, [load])

  const submit = async (run: () => Promise<void>, isUpdate: boolean) => {
    setIsSubmitting(true)
    setSubmitError(null)
    setUpdated(false)
    try {
      await run()
      await load()
      setUpdated(isUpdate)
    } catch (e) {
      setSubmitError(errorMessage(e))
    } finally {
      setIsSubmitting(false)
    }
  }

  return {
    view,
    failure,
    submitError,
    isSubmitting,
    updated,
    reload: load,
    apply: (answers: Answers) => submit(() => api.apply(eventId, answers), false),
    updateAnswers: (answers: Answers) => submit(() => api.updateAnswers(eventId, answers), true),
  }
}
