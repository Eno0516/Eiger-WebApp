import type { CreateEventInput, EventHttpClient, EventSummary, QuestionDraft } from '../types'

// イベント API の呼び出し。HTTP クライアントは本体から渡してもらう。
export function createEventApi(client: EventHttpClient) {
  return {
    async listEvents(circleId: string): Promise<EventSummary[]> {
      const res = (await client.get(`/circles/${circleId}/events`)) as { events: EventSummary[] }
      return res.events
    },
    async createEvent(circleId: string, input: CreateEventInput): Promise<void> {
      const lineGroupUrl = input.lineGroupUrl.trim()
      await client.post(`/circles/${circleId}/events`, { ...input, lineGroupUrl: lineGroupUrl === '' ? null : lineGroupUrl })
    },
    async getDefaultQuestions(circleId: string): Promise<QuestionDraft[]> {
      const res = (await client.get(`/circles/${circleId}/default-questions`)) as { questions: QuestionDraft[] }
      return res.questions
    },
    async setDefaultQuestions(circleId: string, questions: QuestionDraft[]): Promise<void> {
      await client.put(`/circles/${circleId}/default-questions`, { questions })
    },
  }
}

export type EventApi = ReturnType<typeof createEventApi>

const MESSAGES: Record<string, string> = {
  NOT_MEMBER: 'このサークルのメンバーだけが利用できます',
  NOT_ADMIN: 'このサークルの管理者だけが操作できます',
  TITLE_REQUIRED: 'タイトルを入力してください',
  DATE_REQUIRED: '日付を入力してください',
  INVALID_LINE_GROUP_URL: 'LINE グループの URL は、https:// から始まる URL を入力してください',
  QUESTION_LABEL_REQUIRED: '質問の文言を入力してください',
  INVALID_QUESTION_KIND: '質問の種類が不正です',
  OPTIONS_REQUIRED: '選択式の質問には、選択肢を 1 つ以上入力してください',
  INVALID_OPTION: '選択肢が不正です(空の選択肢や、重複した選択肢は設定できません)',
  OPTIONS_NOT_ALLOWED: '自由入力の質問には、選択肢を設定できません',
}

// 失敗を、利用者に見せる文言にする。
export function errorMessage(error: unknown): string {
  const code = (error as { code?: string } | null)?.code
  return (code && MESSAGES[code]) || '操作に失敗しました。もう一度お試しください。'
}
