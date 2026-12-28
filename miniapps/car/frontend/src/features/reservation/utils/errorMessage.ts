// API の失敗(エラーコード)を、利用者に見せる文言にする。
const MESSAGES: Record<string, string> = {
  RESERVATION_CONFLICT: 'その時間帯は、すでに別の予約があります',
  PAST_PERIOD: '過去の時間帯は予約できません',
  INVALID_PERIOD: '終了は開始より後にしてください',
  CAR_UNAVAILABLE: 'この車は現在利用できません',
  NOT_MEMBER: 'このサークルのメンバーだけが予約できます',
  NOT_OWNER: '自分の予約だけ操作できます',
  INVALID_STATUS: 'この予約は、今の状態ではその操作ができません',
  INVALID_DISTANCE: '走行距離は 0 以上の整数で入力してください',
  INVALID_LOCATION_LINK: '駐車位置は、地図のリンク（https://…）で入力してください',
  NOTE_TOO_LONG: 'メモが長すぎます',
  NO_CONFLICT: 'その時間帯は空いています。そのまま予約してください',
  OWN_RESERVATION: '自分の予約と重なる時間帯には、キャンセル待ちできません',
  RESERVATION_IN_USE: '利用中の予約には、キャンセル待ちできません',
  ALREADY_WAITLISTED: 'その時間帯には、すでにキャンセル待ちを申請しています',
}

export function errorMessage(error: unknown): string {
  const code = (error as { code?: string } | null)?.code
  return (code && MESSAGES[code]) || '操作に失敗しました。もう一度お試しください。'
}
