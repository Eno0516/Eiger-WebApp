import type { CarHttpClient } from '../../reservation'
import type { LocationReport } from '../types'

export type ReportInput = { link: string; note: string }

// 位置の自己申告 API の呼び出し。HTTP クライアントは本体から渡してもらう。
export function createLocationApi(client: CarHttpClient) {
  return {
    // 申告がまだない車は null（NOT_FOUND は異常ではない）。
    async getLatest(carId: string): Promise<LocationReport | null> {
      try {
        return (await client.get(`/cars/${carId}/location`)) as LocationReport
      } catch (e) {
        if ((e as { code?: string } | null)?.code === 'NOT_FOUND') return null
        throw e
      }
    },
    async report(reservationId: string, input: ReportInput): Promise<LocationReport> {
      return (await client.post(`/reservations/${reservationId}/location`, input)) as LocationReport
    },
  }
}

export type LocationApi = ReturnType<typeof createLocationApi>
