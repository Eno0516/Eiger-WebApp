import { useCallback, useEffect, useMemo, useState } from 'react'

import { createCarApi, errorMessage, type Car, type CarHttpClient, type Reservation } from '../../reservation'
import { createLocationApi } from '../api/locationApi'
import type { LocationReport } from '../types'

// サークルの車ごとの最新の位置申告と、自分が利用中の予約を取得し、位置の申告を提供する。
export function useCarLocations(circleId: string, client: CarHttpClient) {
  const carApi = useMemo(() => createCarApi(client), [client])
  const api = useMemo(() => createLocationApi(client), [client])
  const [cars, setCars] = useState<Car[]>([])
  const [locations, setLocations] = useState<Record<string, LocationReport | null>>({})
  const [inUse, setInUse] = useState<Reservation[]>([])
  const [loadError, setLoadError] = useState<string | null>(null)
  const [reportError, setReportError] = useState<string | null>(null)
  const [isSubmitting, setIsSubmitting] = useState(false)

  const load = useCallback(async () => {
    try {
      const [c, mine] = await Promise.all([carApi.listCars(circleId), carApi.listMine(circleId)])
      const reports = await Promise.all(c.map((car) => api.getLatest(car.id)))
      setCars(c)
      setLocations(Object.fromEntries(c.map((car, i) => [car.id, reports[i]])))
      setInUse(mine.filter((r) => r.status === 'in_use'))
      setLoadError(null)
    } catch {
      setLoadError('車の場所を読み込めませんでした。時間をおいて再度お試しください。')
    }
  }, [api, carApi, circleId])

  useEffect(() => {
    void load()
  }, [load])

  const report = async (reservationId: string, input: { link: string; note: string }) => {
    setIsSubmitting(true)
    setReportError(null)
    try {
      await api.report(reservationId, input)
      await load()
    } catch (e) {
      setReportError(errorMessage(e))
    } finally {
      setIsSubmitting(false)
    }
  }

  return { cars, locations, inUse, loadError, reportError, isSubmitting, report }
}
