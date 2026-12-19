import { useCallback, useEffect, useMemo, useState } from 'react'

import { createCarApi, errorMessage } from '../api/carApi'
import type { Car, CarHttpClient, Reservation, ReturnInput } from '../types'
import { weekDays } from '../utils/week'

// 表示中の週の車と予約、自分の予約を取得し、週の移動・予約の作成・自分の予約への操作を提供する。
export function useWeekReservations(circleId: string, client: CarHttpClient) {
  const api = useMemo(() => createCarApi(client), [client])
  const [base, setBase] = useState(() => new Date())
  const [cars, setCars] = useState<Car[]>([])
  const [reservations, setReservations] = useState<Reservation[]>([])
  const [mine, setMine] = useState<Reservation[]>([])
  const [actionError, setActionError] = useState<string | null>(null)
  const [loadError, setLoadError] = useState<string | null>(null)
  const [createError, setCreateError] = useState<string | null>(null)
  const [isSubmitting, setIsSubmitting] = useState(false)

  const days = useMemo(() => weekDays(base), [base])

  const load = useCallback(async () => {
    const from = days[0]
    const to = new Date(days[6].getFullYear(), days[6].getMonth(), days[6].getDate() + 1)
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
  }, [api, circleId, days])

  useEffect(() => {
    void load()
  }, [load])

  const shiftWeek = (weeks: number) =>
    setBase((b) => new Date(b.getFullYear(), b.getMonth(), b.getDate() + weeks * 7))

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
  // 成功したかどうかを返す（呼び出し側が入力を閉じるかの判断に使う）。
  const act = async (run: () => Promise<unknown>): Promise<boolean> => {
    setActionError(null)
    try {
      await run()
      await load()
      return true
    } catch (e) {
      setActionError(errorMessage(e))
      return false
    }
  }

  return {
    mine,
    actionError,
    cancel: (id: string) => act(() => api.cancel(id)),
    reschedule: (id: string, start: Date, end: Date) => act(() => api.reschedule(id, start, end)),
    start: (id: string) => act(() => api.start(id)),
    returnCar: (id: string, input: ReturnInput) => act(() => api.returnCar(id, input)),
    days,
    cars,
    reservations,
    loadError,
    createError,
    isSubmitting,
    create,
    prevWeek: () => shiftWeek(-1),
    nextWeek: () => shiftWeek(1),
  }
}
