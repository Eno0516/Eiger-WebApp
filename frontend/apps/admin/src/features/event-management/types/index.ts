export type Event = {
  id: string
  circleId: string
  title: string
  date: string // "YYYY-MM-DD"
  description: string
  formId: string | null
  liffUrl: string
  lineGroupUrl: string
  confirmedAt: string | null
  createdAt: string
}

export type ParticipantStatus = 'applied' | 'confirmed' | 'rejected'

export type EventParticipant = {
  eventId: string
  userId: string
  status: ParticipantStatus
  joinedAt: string
}

export type CreateEventInput = {
  title: string
  date: string // "YYYY-MM-DD"
  description: string
  formId: string | null
  liffUrl: string
  lineGroupUrl: string
}

export type BulkParticipantUpdate = {
  userId: string
  status: ParticipantStatus
}
