import { useMemo, useState } from 'react'

import { createCarApi } from '../api/carApi'
import type { CarHttpClient, ReturnInput } from '../types'
import { errorMessage } from '../utils/errorMessage'

// 自分の予約・キャンセル待ちへの操作（キャンセル・日時変更・利用開始・返却・取り下げ）。
// 成功したら onChanged を呼ぶ（画面の取り直しは呼び出し側の責務）。失敗したら理由を actionError に入れる。
export function useReservationActions(client: CarHttpClient, { onChanged }: { onChanged: () => Promise<void> | void }) {
  const api = useMemo(() => createCarApi(client), [client])
  const [actionError, setActionError] = useState<string | null>(null)

  const act = async (run: () => Promise<unknown>) => {
    setActionError(null)
    try {
      await run()
      await onChanged()
    } catch (e) {
      setActionError(errorMessage(e))
    }
  }

  return {
    actionError,
    cancel: (id: string) => act(() => api.cancel(id)),
    reschedule: (id: string, start: Date, end: Date) => act(() => api.reschedule(id, start, end)),
    start: (id: string) => act(() => api.start(id)),
    returnCar: (id: string, input: ReturnInput) => act(() => api.returnCar(id, input)),
    withdrawWaitlist: (id: string) => act(() => api.withdrawWaitlist(id)),
  }
}
