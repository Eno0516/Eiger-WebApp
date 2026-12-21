import type { Car, CarHttpClient, Reservation, ReturnInput, WaitlistEntry } from '../types'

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
    async listMine(circleId: string): Promise<Reservation[]> {
      const res = (await client.get(`/circles/${circleId}/reservations/mine`)) as { reservations: Reservation[] }
      return res.reservations
    },
    async cancel(reservationId: string): Promise<Reservation> {
      return (await client.post(`/reservations/${reservationId}/cancel`)) as Reservation
    },
    async reschedule(reservationId: string, start: Date, end: Date): Promise<Reservation> {
      return (await client.post(`/reservations/${reservationId}/reschedule`, {
        start: start.toISOString(),
        end: end.toISOString(),
      })) as Reservation
    },
    async start(reservationId: string): Promise<Reservation> {
      return (await client.post(`/reservations/${reservationId}/start`)) as Reservation
    },
    async returnCar(reservationId: string, input: ReturnInput): Promise<Reservation> {
      return (await client.post(`/reservations/${reservationId}/return`, input)) as Reservation
    },
    async createReservation(carId: string, start: Date, end: Date): Promise<Reservation> {
      return (await client.post(`/cars/${carId}/reservations`, {
        start: start.toISOString(),
        end: end.toISOString(),
      })) as Reservation
    },
    // すでに予約が入っている時間帯に、キャンセル待ちを申請する（先に予約している人に通知が届く）。
    async joinWaitlist(carId: string, start: Date, end: Date): Promise<WaitlistEntry> {
      return (await client.post(`/cars/${carId}/waitlist`, {
        start: start.toISOString(),
        end: end.toISOString(),
      })) as WaitlistEntry
    },
    // 自分のキャンセル待ち（キャンセル待ち中で、まだ終わっていないもの）。
    async listMyWaitlist(circleId: string): Promise<WaitlistEntry[]> {
      const res = (await client.get(`/circles/${circleId}/waitlist/mine`)) as { waitlist: WaitlistEntry[] }
      return res.waitlist
    },
    async withdrawWaitlist(waitlistId: string): Promise<WaitlistEntry> {
      return (await client.post(`/waitlist/${waitlistId}/withdraw`)) as WaitlistEntry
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
  NOT_OWNER: '自分の予約だけ操作できます',
  INVALID_STATUS: 'この予約は、今の状態ではその操作ができません',
  INVALID_DISTANCE: '走行距離は 0 以上の整数で入力してください',
  INVALID_LOCATION_LINK: '駐車位置は、地図のリンク（https://…）で入力してください',
  NOTE_TOO_LONG: 'メモが長すぎます',
  NO_CONFLICT: 'その時間帯は空いています。そのまま予約してください',
  OWN_RESERVATION: '自分の予約と重なる時間帯には、キャンセル待ちできません',
  RESERVATION_IN_USE: '利用中の予約には、キャンセル待ちできません',
  ALREADY_WAITLISTED: 'その時間帯には、すでにキャンセル待ちを申請しています',
}

// 予約の失敗を、利用者に見せる文言にする。
export function errorMessage(error: unknown): string {
  const code = (error as { code?: string } | null)?.code
  return (code && MESSAGES[code]) || '操作に失敗しました。もう一度お試しください。'
}
