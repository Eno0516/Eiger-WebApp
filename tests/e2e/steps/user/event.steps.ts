import { expect } from '@playwright/test'
import { Given, When, Then, USER_APP_URL } from '../fixtures'
import { TID } from '../testids'

// ---- Given: ログイン中ユーザーの参加状況 ----

Given('まだ参加申請していない', async () => {
  // 何もしない（参加者データを作らない）。明示のために置いている
})

Given('参加が確定している', async ({ seed, ctx }) => {
  await seed.participant(ctx.eventId, ctx.userId, 'confirmed')
  // 画面は「イベント自体が確定済み（confirmed_at あり）」のときだけ LINE グループへのリンクを出す
  await seed.confirmEvent(ctx.eventId)
})

Given('参加が見送られている', async ({ seed, ctx }) => {
  await seed.participant(ctx.eventId, ctx.userId, 'rejected')
  await seed.confirmEvent(ctx.eventId)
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
  // E2E ではフォームの中身は操作せず、タブを閉じるだけにする（回答の保存は GAS 側の責務）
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
