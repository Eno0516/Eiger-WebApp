export type EventDetail = {
  id: string
  circleId: string
  title: string
  date: string // "YYYY-MM-DD"
  description: string
  liffUrl: string        // 参加申請フォーム（LIFF）の URL
  lineGroupUrl: string   // 参加確定後に案内する LINE グループの招待リンク（将来 LIFF に変わる可能性あり）
  confirmedAt: string | null
}

export type MyParticipantStatus = 'none' | 'applied' | 'confirmed' | 'rejected'

export type ConfirmedMember = {
  userId: string
}
