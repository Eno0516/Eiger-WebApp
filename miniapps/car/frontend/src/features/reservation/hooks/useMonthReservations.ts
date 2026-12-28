import { useCallback, useEffect, useMemo, useState } from 'react'

import { createCarApi } from '../api/carApi'
import { fetchWeek } from '../api/fetchWeek'
import type { Car, CarHttpClient, Reservation, WaitlistEntry } from '../types'

// 渡された日の範囲（月のカレンダーに並ぶ日など）の車・予約・自分の予約・自分のキャンセル待ちを取得して持つ。取り直し(reload)も返す。
export function useMonthReservations(circleId: string, client: CarHttpClient, days: Date[]) {
  const api = useMemo(() => createCarApi(client), [client])
  const [cars, setCars] = useState<Car[]>([])
  const [reservations, setReservations] = useState<Reservation[]>([])
  const [mine, setMine] = useState<Reservation[]>([])
  const [myWaitlist, setMyWaitlist] = useState<WaitlistEntry[]>([])
  const [loadError, setLoadError] = useState<string | null>(null)

  const reload = useCallback(async () => {
    try {
      const week = await fetchWeek(api, circleId, days)
      setCars(week.cars)
      setReservations(week.reservations)
      setMine(week.mine)
      setMyWaitlist(week.myWaitlist)
      setLoadError(null)
    } catch {
      setLoadError('予約を読み込めませんでした。時間をおいて再度お試しください。')
    }
  }, [api, circleId, days])

  useEffect(() => {
    void reload()
  }, [reload])

  return { cars, reservations, mine, myWaitlist, loadError, reload }
}
