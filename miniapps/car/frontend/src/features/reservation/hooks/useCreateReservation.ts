import { useMemo, useState } from 'react'

import { createCarApi } from '../api/carApi'
import type { CarHttpClient } from '../types'
import { errorMessage } from '../utils/errorMessage'

// 予約の作成。成功したら onChanged を呼ぶ（画面の取り直しは呼び出し側の責務）。
// 失敗したら理由を createError に入れる。送信中は isSubmitting が true。
export function useCreateReservation(client: CarHttpClient, { onChanged }: { onChanged: () => Promise<void> | void }) {
  const api = useMemo(() => createCarApi(client), [client])
  const [createError, setCreateError] = useState<string | null>(null)
  const [isSubmitting, setIsSubmitting] = useState(false)

  const create = async (carId: string, start: Date, end: Date) => {
    setIsSubmitting(true)
    setCreateError(null)
    try {
      await api.createReservation(carId, start, end)
      await onChanged()
    } catch (e) {
      setCreateError(errorMessage(e))
    } finally {
      setIsSubmitting(false)
    }
  }

  return { create, createError, isSubmitting }
}
