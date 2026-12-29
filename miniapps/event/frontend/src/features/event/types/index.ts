// 本体が渡す HTTP クライアント(認証・ベース URL は本体の責務)。パスは /api/v1/miniapps/event からの相対。
export interface EventHttpClient {
  get(path: string, params?: Record<string, string>): Promise<unknown>
  post(path: string, body?: unknown): Promise<unknown>
  put(path: string, body?: unknown): Promise<unknown>
}

export type QuestionKind = 'text' | 'single_select' | 'multi_select'

// 管理者が設定する質問の中身(サークルの標準の質問も、イベントの質問も同じ形)。
export type QuestionDraft = {
  label: string
  kind: QuestionKind
  options: string[]
  required: boolean
}

// 一覧の 1 件。参加者だけに見せる案内などは含まれない。
export type EventSummary = {
  id: string
  title: string
  date: string // YYYY-MM-DD
  description: string
}

// 作成フォームの入力。lineGroupUrl は、空文字なら「設定しない」。
export type CreateEventInput = {
  title: string
  date: string
  description: string
  participantNotes: string
  lineGroupUrl: string
}

// イベントの質問(サーバーが ID を振ったもの)。
export type Question = QuestionDraft & { id: string }

// 質問の ID → 回答の配列(自由入力・単一選択は 1 件、複数選択は複数件)。答えていない質問は、キーを持たない。
export type Answers = Record<string, string[]>

// 見ている人の、そのイベントへの参加の状態。
export type ViewState = 'not_applied' | 'applied' | 'confirmed' | 'rejected'

// 参加可の人にだけ、サーバーが返す内容。
export type ParticipantInfo = {
  notes: string
  lineGroupUrl: string | null
  /** 参加可の人のあだ名(本名ではない)。 */
  participants: string[]
}

// イベントページの内容。見る人の状態で、サーバーが返す内容が変わる。
export type EventView = {
  id: string
  title: string
  date: string
  description: string
  state: ViewState
  /** イベントが確定済みか。確定後は、申込や回答の変更ができない。 */
  confirmed: boolean
  questions: Question[]
  myAnswers: Answers
  participant: ParticipantInfo | null
}

// 管理者が見る、申込者 1 人分(あだ名は、アプリ内の名前で、本名ではない)。
export type ParticipantStatus = 'applied' | 'confirmed' | 'rejected'

export type Participant = {
  userId: string
  nickname: string
  status: ParticipantStatus
  answers: Answers
  appliedAt: string
}

// LINE グループへの告知の予約。送信待ちのものだけ、日時の変更と取り消しができる。
export type AnnouncementStatus = 'scheduled' | 'sent' | 'cancelled' | 'failed'

export type Announcement = {
  id: string
  eventId: string
  /** 送信予定日時(ISO 8601)。 */
  scheduledAt: string
  status: AnnouncementStatus
  sentAt: string | null
}

// 予約の一覧と、サークルの LINE グループが連携済みか(未連携だと予約できない)。
export type AnnouncementList = {
  groupLinked: boolean
  announcements: Announcement[]
}
