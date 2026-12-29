import type {
  AnnouncementList,
  Answers,
  CreateEventInput,
  EventHttpClient,
  EventSummary,
  EventView,
  Participant,
  ParticipantStatus,
  Question,
  QuestionDraft,
} from '../types'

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
    async getEvent(eventId: string): Promise<EventView> {
      return (await client.get(`/events/${eventId}`)) as EventView
    },
    async apply(eventId: string, answers: Answers): Promise<void> {
      await client.post(`/events/${eventId}/application`, { answers })
    },
    async updateAnswers(eventId: string, answers: Answers): Promise<void> {
      await client.put(`/events/${eventId}/application`, { answers })
    },
    // 確定は取り消せない。確定後は、申込・回答の変更・参加者の更新・質問の変更ができない。
    async confirmEvent(eventId: string): Promise<void> {
      await client.post(`/events/${eventId}/confirmation`)
    },
    async listParticipants(eventId: string): Promise<Participant[]> {
      const res = (await client.get(`/events/${eventId}/participants`)) as { participants: Participant[] }
      return res.participants
    },
    // 一括でも 1 人でも同じ。1 人でも申込のない人が混ざると、誰も変わらない(サーバー側で、全員成功か何も変えないかを保証する)。
    async decideParticipants(eventId: string, userIds: string[], status: Exclude<ParticipantStatus, 'applied'>): Promise<void> {
      await client.put(`/events/${eventId}/participants/status`, { userIds, status })
    },
    async listAnnouncements(eventId: string): Promise<AnnouncementList> {
      return (await client.get(`/events/${eventId}/announcements`)) as AnnouncementList
    },
    // scheduledAt は ISO 8601(タイムゾーン付き)。過去の日時や、LINE グループが未連携のときは、サーバーが断る。
    async scheduleAnnouncement(eventId: string, scheduledAt: string): Promise<void> {
      await client.post(`/events/${eventId}/announcements`, { scheduledAt })
    },
    async rescheduleAnnouncement(announcementId: string, scheduledAt: string): Promise<void> {
      await client.put(`/announcements/${announcementId}`, { scheduledAt })
    },
    // 取り消しても記録は残る(取り消し済みとして一覧に出る)。
    async cancelAnnouncement(announcementId: string): Promise<void> {
      await client.post(`/announcements/${announcementId}/cancellation`)
    },
    async getQuestions(eventId: string): Promise<Question[]> {
      const res = (await client.get(`/events/${eventId}/questions`)) as { questions: Question[] }
      return res.questions
    },
    async setQuestions(eventId: string, questions: QuestionDraft[]): Promise<void> {
      await client.put(`/events/${eventId}/questions`, { questions })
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
  ALREADY_APPLIED: 'すでに参加を申し込んでいます',
  NOT_APPLIED: '参加を申し込んでいません',
  APPLICATION_CLOSED: '見送りとなったため、回答は変更できません',
  ANSWER_REQUIRED: '必須の質問に答えてください',
  INVALID_ANSWER: '回答が不正です。選択肢や文字数を確認してください',
  UNKNOWN_QUESTION: '質問が変更されました。ページを開き直してください',
  NOT_FOUND: '対象の申込が見つかりませんでした。誰も変更されていません。一覧を更新したので、もう一度お試しください',
  INVALID_STATUS: '状態は、参加可か見送りのどちらかを指定してください',
  NO_TARGETS: '対象の参加者を選んでください',
  EVENT_CONFIRMED: 'このイベントは確定済みのため、変更できません',
  QUESTIONS_LOCKED: '参加申込が入ったため、質問は変更できません',
  QUESTIONS_CHANGED: '質問が変更されたため、もう一度お試しください',
  PAST_SCHEDULE: '過去の日時は予約できません',
  GROUP_NOT_LINKED: 'サークルの LINE グループが連携されていません',
  NOT_SCHEDULED: '送信済み、または取り消し済みの予約は変更できません',
}

// 失敗を、利用者に見せる文言にする。
export function errorMessage(error: unknown): string {
  const code = (error as { code?: string } | null)?.code
  return (code && MESSAGES[code]) || '操作に失敗しました。もう一度お試しください。'
}
