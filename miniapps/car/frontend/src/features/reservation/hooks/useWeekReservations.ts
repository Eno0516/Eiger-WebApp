import { useCallback, useEffect, useMemo, useState } from 'react'

import { createCarApi, errorMessage } from '../api/carApi'
import type { Car, CarHttpClient, Reservation, ReturnInput, WaitlistEntry } from '../types'
import { weekDays } from '../utils/week'

// 表示中の週の車と予約、自分の予約を取得し、週の移動・予約の作成・キャンセル待ちの申請・自分の予約への操作を提供する。
export function useWeekReservations(circleId: string, client: CarHttpClient) {
  const api = useMemo(() => createCarApi(client), [client])
  const [base, setBase] = useState(() => new Date())
  const [cars, setCars] = useState<Car[]>([])
  const [reservations, setReservations] = useState<Reservation[]>([])
  const [mine, setMine] = useState<Reservation[]>([])
  const [myWaitlist, setMyWaitlist] = useState<WaitlistEntry[]>([])
  const [actionError, setActionError] = useState<string | null>(null)
  const [loadError, setLoadError] = useState<string | null>(null)
  const [createError, setCreateError] = useState<string | null>(null)
  const [isSubmitting, setIsSubmitting] = useState(false)
  // 直前の予約が、先に入っている予約と重なって断られたか（キャンセル待ちを申請できるか）。
  const [canWaitlist, setCanWaitlist] = useState(false)
  const [createNotice, setCreateNotice] = useState<string | null>(null)

  const days = useMemo(() => weekDays(base), [base])

  const load = useCallback(async () => {
    const from = days[0]
    const to = new Date(days[6].getFullYear(), days[6].getMonth(), days[6].getDate() + 1)
    try {
      const [c, r, m, w] = await Promise.all([
        api.listCars(circleId),
        api.listReservations(circleId, from, to),
        api.listMine(circleId),
        api.listMyWaitlist(circleId),
      ])
      setCars(c)
      setReservations(r)
      setMine(m)
      setMyWaitlist(w)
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
    setCreateNotice(null)
    setCanWaitlist(false)
    try {
      await api.createReservation(carId, start, end)
      await load()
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
      await load()
      setCreateNotice('キャンセル待ちを申請しました。先に予約している方に、キャンセル待ちがいることをお知らせしました。')
    } catch (e) {
      setCreateError(errorMessage(e))
    } finally {
      setIsSubmitting(false)
    }
  }

  // 自分の予約・キャンセル待ちへの操作（キャンセル・利用開始・返却・取り下げ）。成功したら取り直し、失敗したら理由を出す。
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
    myWaitlist,
    withdrawWaitlist: (id: string) => act(() => api.withdrawWaitlist(id)),
    days,
    cars,
    reservations,
    loadError,
    createError,
    createNotice,
    canWaitlist,
    isSubmitting,
    create,
    waitlist,
    prevWeek: () => shiftWeek(-1),
    nextWeek: () => shiftWeek(1),
  }
}
