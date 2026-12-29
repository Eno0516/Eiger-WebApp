import { useCallback, useEffect, useMemo, useState } from 'react'

import { createEventApi, errorMessage } from '../api/eventApi'
import type { EventHttpClient, Participant, ParticipantStatus } from '../types'

// 申込者の一覧(管理者のみ)を取得し、参加可・見送りの決定を提供する。participants は、取得が終わるまで null。
// 決定の後は(失敗しても)一覧を取り直す。
export function useParticipants(eventId: string, client: EventHttpClient) {
  const api = useMemo(() => createEventApi(client), [client])
  const [participants, setParticipants] = useState<Participant[] | null>(null)
  const [loadError, setLoadError] = useState<string | null>(null)
  const [decideError, setDecideError] = useState<string | null>(null)
  const [isDeciding, setIsDeciding] = useState(false)

  const load = useCallback(async () => {
    try {
      setParticipants(await api.listParticipants(eventId))
      setLoadError(null)
    } catch (e) {
      const notAdmin = (e as { code?: string } | null)?.code === 'NOT_ADMIN'
      setLoadError(notAdmin ? errorMessage(e) : '申込者を読み込めませんでした。時間をおいて再度お試しください。')
    }
  }, [api, eventId])

  useEffect(() => {
    void load()
  }, [load])

  // 成功したら true を返す(呼び出し側が選択を解除するため)。
  const decide = async (userIds: string[], status: Exclude<ParticipantStatus, 'applied'>): Promise<boolean> => {
    setIsDeciding(true)
    setDecideError(null)
    try {
      await api.decideParticipants(eventId, userIds, status)
      await load()
      return true
    } catch (e) {
      setDecideError(errorMessage(e))
      await load()
      return false
    } finally {
      setIsDeciding(false)
    }
  }

  return { participants, loadError, decideError, isDeciding, decide, reload: load }
}
