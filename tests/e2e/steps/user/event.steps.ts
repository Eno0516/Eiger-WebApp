import { expect } from '@playwright/test'
import { Given, When, Then, USER_APP_URL } from '../fixtures'
import { TID } from '../testids'

// ---- Given: ログイン中ユーザーの参加状況 ----

Given('まだ参加申請していない', async () => {
  // 何もしない（参加者データを作らない）。明示のために置いている
})

Given('参加が確定している', async ({ seed, ctx }) => {
  // TODO(Copilot): seed.participant に「ログイン中のユーザー」を渡せるようにするか検討する
  // 注意: 画面は「イベント自体が確定済み（confirmed_at あり）」のときだけ LINE グループのリンクを出す。
  //   参加者を confirmed にするだけでなく、イベントの確定（POST /events/{id}/confirm）も行うこと
  await seed.participant(ctx.eventId, 'confirmed')
})

Given('参加が見送られている', async ({ seed, ctx }) => {
  await seed.participant(ctx.eventId, 'rejected')
})

// ---- When ----

When('イベント詳細ページを開く', async ({ page, ctx }) => {
  await page.goto(`${USER_APP_URL}/circles/${ctx.circleId}/events/${ctx.eventId}`)
})

When('イベント詳細ページでフォームに回答する', async ({ page, ctx }) => {
  await page.goto(`${USER_APP_URL}/circles/${ctx.circleId}/events/${ctx.eventId}`)
  // フォーム（LIFF）は別タブで開き、タブが閉じたら参加申請 API が呼ばれる
  const popupPromise = page.waitForEvent('popup')
  await page.getByTestId(TID.eventApplyFormButton).click()
  const popup = await popupPromise
  // TODO(Copilot): E2E ではフォームの中身は操作せず、タブを閉じるだけにするか決める
  await popup.close()
})

// ---- Then ----

Then('参加状況が「審査中」になる', async ({ page }) => {
  await expect(page.getByTestId(TID.eventStatusApplied)).toBeVisible()
  await expect(page.getByTestId(TID.eventApplyFormButton)).toBeHidden()
})

Then('LINE グループへのリンクが表示される', async ({ page }) => {
  await expect(page.getByTestId(TID.eventLineGroupLink)).toBeVisible()
})

Then('LINE グループへのリンクは表示されない', async ({ page }) => {
  await expect(page.getByTestId(TID.eventLineGroupLink)).toBeHidden()
})

Then('参加メンバーの一覧が表示される', async ({ page }) => {
  await expect(page.getByTestId(TID.eventConfirmedMembers)).toBeVisible()
})

Then('参加できなかったことが表示される', async ({ page }) => {
  await expect(page.getByTestId(TID.eventStatusRejected)).toBeVisible()
})
