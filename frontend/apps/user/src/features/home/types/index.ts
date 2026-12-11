export type HomeCircle = {
  id: string
  name: string
  description: string
}

// ログインユーザーとサークルの関係。
// none: 未申請 / pending: 承認待ち / member: 参加済み（サークルに入れる）
export type MembershipStatus = 'none' | 'pending' | 'member'
