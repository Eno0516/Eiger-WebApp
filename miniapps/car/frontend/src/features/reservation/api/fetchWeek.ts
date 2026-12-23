import type { Car, Reservation } from '../types'
import { weekRange } from '../utils/week'
import type { CarApi } from './carApi'

export type WeekData = { cars: Car[]; reservations: Reservation[]; mine: Reservation[] }

// 表示する週の車・予約・自分の予約を、まとめて取得する。state は持たない。
export async function fetchWeek(api: CarApi, circleId: string, days: Date[]): Promise<WeekData> {
  const { from, to } = weekRange(days)
  const [cars, reservations, mine] = await Promise.all([
    api.listCars(circleId),
    api.listReservations(circleId, from, to),
    api.listMine(circleId),
  ])
  return { cars, reservations, mine }
}
