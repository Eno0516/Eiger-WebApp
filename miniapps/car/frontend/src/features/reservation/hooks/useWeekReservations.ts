import { useCallback, useEffect, useMemo, useState } from 'react'

import { createCarApi, errorMessage } from '../api/carApi'
import { fetchWeek } from '../api/fetchWeek'
import type { Car, CarHttpClient, Reservation } from '../types'
import { weekDays } from '../utils/week'

// 表示中の週の車と予約、自分の予約を取得し、週の移動・取り直し(reload)・予約の作成を提供する。
export function useWeekReservations(circleId: string, client: CarHttpClient) {
  const api = useMemo(() => createCarApi(client), [client])
  const [base, setBase] = useState(() => new Date())
  const [cars, setCars] = useState<Car[]>([])
  const [reservations, setReservations] = useState<Reservation[]>([])
  const [mine, setMine] = useState<Reservation[]>([])
  const [loadError, setLoadError] = useState<string | null>(null)
  const [createError, setCreateError] = useState<string | null>(null)
  const [isSubmitting, setIsSubmitting] = useState(false)

  const days = useMemo(() => weekDays(base), [base])

  const load = useCallback(async () => {
    try {
      const week = await fetchWeek(api, circleId, days)
      setCars(week.cars)
      setReservations(week.reservations)
      setMine(week.mine)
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

  return {
    mine,
    reload: load,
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
