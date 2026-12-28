import { useCallback, useEffect, useMemo, useState } from 'react'

import { createEventApi, errorMessage } from '../api/eventApi'
import type { CreateEventInput, EventHttpClient, EventSummary } from '../types'

// サークルのイベントの一覧を取得し、作成(管理者のみ)を提供する。作成に成功したら、一覧を取り直す。
export function useEvents(circleId: string, client: EventHttpClient) {
  const api = useMemo(() => createEventApi(client), [client])
  const [events, setEvents] = useState<EventSummary[]>([])
  const [loadError, setLoadError] = useState<string | null>(null)
  const [createError, setCreateError] = useState<string | null>(null)
  const [isSubmitting, setIsSubmitting] = useState(false)

  const load = useCallback(async () => {
    try {
      setEvents(await api.listEvents(circleId))
      setLoadError(null)
    } catch {
      setLoadError('イベントを読み込めませんでした。時間をおいて再度お試しください。')
    }
  }, [api, circleId])

  useEffect(() => {
    void load()
  }, [load])

  const create = async (input: CreateEventInput) => {
    setIsSubmitting(true)
    setCreateError(null)
    try {
      await api.createEvent(circleId, input)
      await load()
    } catch (e) {
      setCreateError(errorMessage(e))
    } finally {
      setIsSubmitting(false)
    }
  }

  return { events, loadError, createError, isSubmitting, create }
}
