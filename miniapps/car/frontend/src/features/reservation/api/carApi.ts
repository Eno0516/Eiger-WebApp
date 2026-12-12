import type { Car, CarHttpClient, Reservation } from '../types'

// 車の予約 API の呼び出し。HTTP クライアントは本体から渡してもらう。
export function createCarApi(client: CarHttpClient) {
  return {
    async listCars(circleId: string): Promise<Car[]> {
      const res = (await client.get(`/circles/${circleId}/cars`)) as { cars: Car[] }
      return res.cars
    },
    async listReservations(circleId: string, from: Date, to: Date): Promise<Reservation[]> {
      const res = (await client.get(`/circles/${circleId}/reservations`, {
        from: from.toISOString(),
        to: to.toISOString(),
      })) as { reservations: Reservation[] }
      return res.reservations
    },
    async createReservation(carId: string, start: Date, end: Date): Promise<Reservation> {
      return (await client.post(`/cars/${carId}/reservations`, {
        start: start.toISOString(),
        end: end.toISOString(),
      })) as Reservation
    },
  }
}

export type CarApi = ReturnType<typeof createCarApi>

const MESSAGES: Record<string, string> = {
  RESERVATION_CONFLICT: 'その時間帯は、すでに別の予約があります',
  PAST_PERIOD: '過去の時間帯は予約できません',
  INVALID_PERIOD: '終了は開始より後にしてください',
  CAR_UNAVAILABLE: 'この車は現在利用できません',
  NOT_MEMBER: 'このサークルのメンバーだけが予約できます',
}

// 予約の失敗を、利用者に見せる文言にする。
export function errorMessage(error: unknown): string {
  const code = (error as { code?: string } | null)?.code
  return (code && MESSAGES[code]) || '予約に失敗しました。もう一度お試しください。'
}
