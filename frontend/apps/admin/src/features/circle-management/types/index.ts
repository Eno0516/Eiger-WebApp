export type Circle = {
  id: string
  name: string
  description: string
  applicationFormUrl: string
  createdAt: string
  updatedAt: string
}

export type CircleMember = {
  circleId: string
  userId: string
  role: CircleRole
  joinedAt: string
}

export type CircleRole = 'visitor' | 'member' | 'admin'

export type CreateCircleInput = {
  name: string
  description: string
  applicationFormUrl: string
  spreadsheetId: string
}

export type UpdateMemberRoleInput = {
  circleId: string
  userId: string
  role: CircleRole
}
