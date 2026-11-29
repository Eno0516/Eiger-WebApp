export type CircleRole = 'admin' | 'member' | 'visitor'

export interface Circle {
  id: string
  name: string
  description: string
  applicationFormUrl: string
  createdAt: string
  updatedAt: string
}

export interface CircleMember {
  circleId: string
  userId: string
  role: CircleRole
  joinedAt: string
}

export interface FormResponse {
  // Google Spreadsheet から取得した Form 回答の行データ
  // キーは列名、値はセルの値
  [column: string]: string
}
