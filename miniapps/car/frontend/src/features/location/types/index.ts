// 車ごとの最新の位置申告。日時は API が返す RFC3339 文字列のまま持つ。
export type LocationReport = {
  carId: string
  reservationId: string
  memberId: string
  link: string
  note: string
  reportedAt: string
}
