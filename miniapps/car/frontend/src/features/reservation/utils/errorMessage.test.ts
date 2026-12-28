import { describe, expect, it } from 'vitest'

import { errorMessage } from './errorMessage'

describe('errorMessage', () => {
  it('時間帯が重なったときは、重なっていると伝える', () => {
    expect(errorMessage({ code: 'RESERVATION_CONFLICT', message: 'x' })).toContain('すでに')
  })

  it('過去の時間帯のときは、過去は予約できないと伝える', () => {
    expect(errorMessage({ code: 'PAST_PERIOD', message: 'x' })).toContain('過去')
  })

  it('自分の予約でないときは、自分の予約だけ操作できると伝える', () => {
    expect(errorMessage({ code: 'NOT_OWNER', message: 'x' })).toContain('自分の予約')
  })

  it('キャンセル待ちを二重に申請したときは、すでに申請済みと伝える', () => {
    expect(errorMessage({ code: 'ALREADY_WAITLISTED', message: 'x' })).toContain('すでにキャンセル待ち')
  })

  it('空いている時間帯にキャンセル待ちしたときは、そのまま予約できると伝える', () => {
    expect(errorMessage({ code: 'NO_CONFLICT', message: 'x' })).toContain('空いて')
  })

  it('知らないエラーは、汎用のメッセージにする', () => {
    expect(errorMessage(new Error('boom'))).toBe('操作に失敗しました。もう一度お試しください。')
  })
})
