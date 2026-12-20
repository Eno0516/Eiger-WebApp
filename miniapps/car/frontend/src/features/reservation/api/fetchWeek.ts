import type { Car, Reservation } from '../types'
import type { CarApi } from './carApi'

export type WeekData = { cars: Car[]; reservations: Reservation[]; mine: Reservation[] }

// 表示する週の車・予約・自分の予約を、まとめて取得する。state は持たない。
export async function fetchWeek(api: CarApi, circleId: string, days: Date[]): Promise<WeekData> {
  const from = days[0]
  const last = days[days.length - 1]
  const to = new Date(last.getFullYear(), last.getMonth(), last.getDate() + 1)
  const [cars, reservations, mine] = await Promise.all([
    api.listCars(circleId),
    api.listReservations(circleId, from, to),
    api.listMine(circleId),
  ])
  return { cars, reservations, mine }
}
