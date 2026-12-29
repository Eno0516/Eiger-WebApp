import { expect } from '@playwright/test'
import { Given, Then, USER_APP_URL } from './fixtures'
import { TID } from './testids'

// ---- Given: ログイン状態 ----

Given('ログインしていない', async ({ page }) => {
  // 何もしない（localStorage にトークンがない状態）。明示のために置いている
  void page
})

Given('登録済みユーザーとしてログインしている', async ({ loginAs }) => {
  await loginAs('registered_user')
})

Given('サークル管理者としてログインしている', async ({ loginAs }) => {
  // 先に「サークルにイベントがある」でサークルを作っておくこと（そのサークルの管理者になる）
  await loginAs('circle_admin')
})

Given('システム管理者としてログインしている', async ({ loginAs }) => {
  await loginAs('system_admin')
})

// ---- Given: テストデータ ----

Given('サークルにイベントがある', async ({ seed, ctx }) => {
  const { circleId } = await seed.circle()
  const { eventId } = await seed.event(circleId)
  ctx.circleId = circleId
  ctx.eventId = eventId
})

// ---- Then: 画面の移動先 ----

Then('ログイン画面が表示される', async ({ page }) => {
  await expect(page).toHaveURL(`${USER_APP_URL}/login`)
  await expect(page.getByTestId(TID.lineLoginButton)).toBeVisible()
})

Then('ホーム画面が表示される', async ({ page }) => {
  await expect(page).toHaveURL(`${USER_APP_URL}/`)
  await expect(page.getByTestId(TID.homePage)).toBeVisible()
})

Then('イベント詳細ページが表示される', async ({ page, ctx }) => {
  await expect(page).toHaveURL(`${USER_APP_URL}/events/${ctx.eventId}`)
  // ログイン画面に戻されていないこと(イベントの中身は、メンバーかどうかで変わるため、ここでは見ない)
  await expect(page.getByTestId(TID.lineLoginButton)).toHaveCount(0)
})
