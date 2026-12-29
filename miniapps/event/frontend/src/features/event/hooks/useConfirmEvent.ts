import { useMemo, useState } from 'react'

import { createEventApi, errorMessage } from '../api/eventApi'
import type { EventHttpClient } from '../types'

// イベントの確定(管理者のみ)。成功したら true を返す(呼び出し側が、表示を取り直すため)。
export function useConfirmEvent(eventId: string, client: EventHttpClient) {
  const api = useMemo(() => createEventApi(client), [client])
  const [error, setError] = useState<string | null>(null)
  const [isConfirming, setIsConfirming] = useState(false)

  const confirm = async (): Promise<boolean> => {
    setIsConfirming(true)
    setError(null)
    try {
      await api.confirmEvent(eventId)
      return true
    } catch (e) {
      setError(errorMessage(e))
      return false
    } finally {
      setIsConfirming(false)
    }
  }

  return { error, isConfirming, confirm }
}
