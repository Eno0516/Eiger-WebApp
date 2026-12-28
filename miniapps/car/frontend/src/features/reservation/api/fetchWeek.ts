import type { Car, Reservation, WaitlistEntry } from '../types'
import { weekRange } from '../utils/week'
import type { CarApi } from './carApi'

export type WeekData = { cars: Car[]; reservations: Reservation[]; mine: Reservation[]; myWaitlist: WaitlistEntry[] }

// 表示する週の車・予約・自分の予約・自分のキャンセル待ちを、まとめて取得する。state は持たない。
export async function fetchWeek(api: CarApi, circleId: string, days: Date[]): Promise<WeekData> {
  const { from, to } = weekRange(days)
  const [cars, reservations, mine, myWaitlist] = await Promise.all([
    api.listCars(circleId),
    api.listReservations(circleId, from, to),
    api.listMine(circleId),
    api.listMyWaitlist(circleId),
  ])
  return { cars, reservations, mine, myWaitlist }
}
