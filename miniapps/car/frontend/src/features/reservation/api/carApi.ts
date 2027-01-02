import type { Car, CarHttpClient, Reservation, ReturnInput } from '../types'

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
  }
}

export type CarApi = ReturnType<typeof createCarApi>
