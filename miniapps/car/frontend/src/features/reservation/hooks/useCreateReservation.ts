import { useMemo, useState } from 'react'

import { createCarApi } from '../api/carApi'
import type { CarHttpClient } from '../types'
import { errorMessage } from '../utils/errorMessage'

// 予約の作成と、重なって断られたときのキャンセル待ちの申請。成功したら onChanged を呼ぶ（画面の取り直しは呼び出し側の責務）。
// 失敗したら理由を createError に入れる。送信中は isSubmitting が true。
export function useCreateReservation(client: CarHttpClient, { onChanged }: { onChanged: () => Promise<void> | void }) {
  const api = useMemo(() => createCarApi(client), [client])
  const [createError, setCreateError] = useState<string | null>(null)
  const [isSubmitting, setIsSubmitting] = useState(false)

  // 直前の予約が、先に入っている予約と重なって断られたか（キャンセル待ちを申請できるか）。
  const [canWaitlist, setCanWaitlist] = useState(false)
  const [createNotice, setCreateNotice] = useState<string | null>(null)

  const create = async (carId: string, start: Date, end: Date) => {
    setIsSubmitting(true)
    setCreateError(null)
    setCreateNotice(null)
    setCanWaitlist(false)
    try {
      await api.createReservation(carId, start, end)
      await onChanged()
    } catch (e) {
      setCreateError(errorMessage(e))
      setCanWaitlist((e as { code?: string } | null)?.code === 'RESERVATION_CONFLICT')
    } finally {
      setIsSubmitting(false)
    }
  }

  // 先に予約が入っている時間帯に、キャンセル待ちを申請する。先に予約している人には、サーバーから通知が届く。
  const waitlist = async (carId: string, start: Date, end: Date) => {
    setIsSubmitting(true)
    setCreateError(null)
    setCreateNotice(null)
    try {
      await api.joinWaitlist(carId, start, end)
      setCanWaitlist(false)
      await onChanged()
      setCreateNotice('キャンセル待ちを申請しました。先に予約している方に、キャンセル待ちがいることをお知らせしました。')
    } catch (e) {
      setCreateError(errorMessage(e))
    } finally {
      setIsSubmitting(false)
    }
  }

  return { create, waitlist, createError, createNotice, canWaitlist, isSubmitting }
}
