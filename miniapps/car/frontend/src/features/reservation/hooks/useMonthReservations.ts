import { useCallback, useEffect, useMemo, useState } from 'react'

import { createCarApi, errorMessage } from '../api/carApi'
import type { Car, CarHttpClient, Reservation, ReturnInput } from '../types'
import { monthWeeks } from '../utils/month'

// 表示中の月の車と予約、自分の予約を取得し、月の移動・予約の作成・自分の予約への操作を提供する。
export function useMonthReservations(circleId: string, client: CarHttpClient) {
  const api = useMemo(() => createCarApi(client), [client])
  const [base, setBase] = useState(() => new Date())
  const [cars, setCars] = useState<Car[]>([])
  const [reservations, setReservations] = useState<Reservation[]>([])
  const [mine, setMine] = useState<Reservation[]>([])
  const [actionError, setActionError] = useState<string | null>(null)
  const [loadError, setLoadError] = useState<string | null>(null)
  const [createError, setCreateError] = useState<string | null>(null)
  const [isSubmitting, setIsSubmitting] = useState(false)

  const month = useMemo(() => new Date(base.getFullYear(), base.getMonth(), 1), [base])
  const weeks = useMemo(() => monthWeeks(month), [month])

  // カレンダーに並ぶ日（前後の月の日も含む）の範囲で取得する。
  const load = useCallback(async () => {
    const lastDay = weeks[weeks.length - 1][6]
    const from = weeks[0][0]
    const to = new Date(lastDay.getFullYear(), lastDay.getMonth(), lastDay.getDate() + 1)
    try {
      const [c, r, m] = await Promise.all([
        api.listCars(circleId),
        api.listReservations(circleId, from, to),
        api.listMine(circleId),
      ])
      setCars(c)
      setReservations(r)
      setMine(m)
      setLoadError(null)
    } catch {
      setLoadError('予約を読み込めませんでした。時間をおいて再度お試しください。')
    }
  }, [api, circleId, weeks])

  useEffect(() => {
    void load()
  }, [load])

  // 月の 1 日を基準に動かす（31 日などから動かしても月を飛ばさない）。
  const shiftMonth = (months: number) => setBase((b) => new Date(b.getFullYear(), b.getMonth() + months, 1))

  const create = async (carId: string, start: Date, end: Date) => {
    setIsSubmitting(true)
    setCreateError(null)
    try {
      await api.createReservation(carId, start, end)
      await load()
    } catch (e) {
      setCreateError(errorMessage(e))
    } finally {
      setIsSubmitting(false)
    }
  }

  // 自分の予約への操作（キャンセル・利用開始・返却）。成功したら取り直し、失敗したら理由を出す。
  const act = async (run: () => Promise<unknown>) => {
    setActionError(null)
    try {
      await run()
      await load()
    } catch (e) {
      setActionError(errorMessage(e))
    }
  }

  return {
    mine,
    actionError,
    cancel: (id: string) => act(() => api.cancel(id)),
    reschedule: (id: string, start: Date, end: Date) => act(() => api.reschedule(id, start, end)),
    start: (id: string) => act(() => api.start(id)),
    returnCar: (id: string, input: ReturnInput) => act(() => api.returnCar(id, input)),
    month,
    weeks,
    cars,
    reservations,
    loadError,
    createError,
    isSubmitting,
    create,
    prevMonth: () => shiftMonth(-1),
    nextMonth: () => shiftMonth(1),
  }
}
