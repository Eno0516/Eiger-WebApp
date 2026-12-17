export type Car = {
  id: string
  circleId: string
  name: string
  plateNumber: string
  available: boolean
}

export type ReservationStatus = 'reserved' | 'in_use' | 'returned' | 'cancelled'

// 日時は API が返す RFC3339 文字列のまま持つ。
export type Reservation = {
  id: string
  carId: string
  circleId: string
  memberId: string
  start: string
  end: string
  status: ReservationStatus
  // 予約した人の表示名。カレンダー用の一覧でだけ付く（分からなければ無い）。
  memberName?: string
  distanceKm?: number
  returnNote?: string
  returnedAt?: string
}

export type WaitlistStatus = 'waiting' | 'withdrawn'

// キャンセル待ちの申請。日時は RFC3339 文字列。
export type WaitlistEntry = {
  id: string
  carId: string
  circleId: string
  memberId: string
  start: string
  end: string
  status: WaitlistStatus
  createdAt: string
}

// 本体（ホスト）から渡される HTTP クライアント。
// パスは車の API のルート（/api/v1/miniapps/car 以降）で、認証・ベース URL・エラー変換は本体の責務。
// 失敗時は { code, message } を持つエラーで reject する。
export interface CarHttpClient {
  get(path: string, params?: Record<string, string>): Promise<unknown>
  post(path: string, body?: unknown): Promise<unknown>
}

// 返却の入力。駐車位置は任意（リンクを入れたときだけ位置情報として共有される）。
export type ReturnInput = {
  distanceKm: number
  note: string
  parkingLink?: string
  parkingNote?: string
}
