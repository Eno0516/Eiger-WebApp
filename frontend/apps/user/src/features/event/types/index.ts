export type EventDetail = {
  id: string
  circleId: string
  title: string
  date: string // "YYYY-MM-DD"
  description: string
  liffUrl: string        // 直接 LIFF を開く場合に使用
  confirmedAt: string | null
}

export type MyParticipantStatus = 'none' | 'applied' | 'confirmed' | 'rejected'

export type ConfirmedMember = {
  userId: string
}
