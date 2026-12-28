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
