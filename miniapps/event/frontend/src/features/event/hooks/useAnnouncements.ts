import { useCallback, useEffect, useMemo, useState } from 'react'

import { createEventApi, errorMessage } from '../api/eventApi'
import type { AnnouncementList, EventHttpClient } from '../types'

// <input type="datetime-local"> の値(例: 2026-12-24T09:00)は、利用者の端末のタイムゾーンの日時。サーバーには、タイムゾーン付きで送る。
function toIso(local: string): string {
  return new Date(local).toISOString()
}

// LINE グループへの告知の予約(管理者のみ)。data は、取得が終わるまで null。
// 登録・変更・取り消しのあとは(失敗しても)一覧を取り直す。操作が成功したら true を返す(呼び出し側が入力を空にするため)。
export function useAnnouncements(eventId: string, client: EventHttpClient) {
  const api = useMemo(() => createEventApi(client), [client])
  const [data, setData] = useState<AnnouncementList | null>(null)
  const [loadError, setLoadError] = useState<string | null>(null)
  const [actionError, setActionError] = useState<string | null>(null)
  const [isBusy, setIsBusy] = useState(false)

  const load = useCallback(async () => {
    try {
      setData(await api.listAnnouncements(eventId))
      setLoadError(null)
    } catch (e) {
      const notAdmin = (e as { code?: string } | null)?.code === 'NOT_ADMIN'
      setLoadError(notAdmin ? errorMessage(e) : '告知の予約を読み込めませんでした。時間をおいて再度お試しください。')
    }
  }, [api, eventId])

  useEffect(() => {
    void load()
  }, [load])

  const run = async (action: () => Promise<void>): Promise<boolean> => {
    setIsBusy(true)
    setActionError(null)
    try {
      await action()
      await load()
      return true
    } catch (e) {
      setActionError(errorMessage(e))
      await load()
      return false
    } finally {
      setIsBusy(false)
    }
  }

  return {
    data,
    loadError,
    actionError,
    isBusy,
    schedule: (local: string) => run(() => api.scheduleAnnouncement(eventId, toIso(local))),
    reschedule: (id: string, local: string) => run(() => api.rescheduleAnnouncement(id, toIso(local))),
    cancel: (id: string) => run(() => api.cancelAnnouncement(id)),
  }
}
