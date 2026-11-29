import { expect } from '@playwright/test'
import { Given, When, Then, ADMIN_APP_URL, USER_APP_URL } from '../fixtures'
import { TID } from '../testids'

Given('参加申請中のユーザーがいる', async ({ seed, ctx }) => {
  const { userId } = await seed.user('registered_user')
  await seed.participant(ctx.eventId, userId, 'applied')
  ctx.applicantUserId = userId
})

When('参加者管理画面で申請中のユーザーを参加にして確定する', async ({ page, ctx }) => {
  await page.goto(`${ADMIN_APP_URL}/admin/circles/${ctx.circleId}/events/${ctx.eventId}`)
  const row = page.locator(`[data-testid="${TID.participantRow}"][data-user-id="${ctx.applicantUserId}"]`)
  await row.getByTestId(TID.participantStatusSelect).selectOption('confirmed')
  await page.getByTestId(TID.eventConfirmButton).click()
})

Then('確定ボタンが押せなくなる', async ({ page }) => {
  await expect(page.getByTestId(TID.eventConfirmButton)).toBeDisabled()
})

Then('そのユーザーのイベント詳細ページに LINE グループへのリンクが表示される', async ({ browser, signInAs, ctx }) => {
  // 管理者とは別のブラウザ（別の localStorage）で、申請者としてログインし直して開く
  const context = await browser.newContext()
  const userPage = await context.newPage()
  await signInAs(userPage, ctx.applicantUserId)
  await userPage.goto(`${USER_APP_URL}/circles/${ctx.circleId}/events/${ctx.eventId}`)
  await expect(userPage.getByTestId(TID.eventLineGroupLink)).toBeVisible()
  await context.close()
})
