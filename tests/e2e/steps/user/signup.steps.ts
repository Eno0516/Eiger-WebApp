import { When, USER_APP_URL } from '../fixtures'

When('初期登録ページを開く', async ({ page }) => {
  await page.goto(`${USER_APP_URL}/sign_up`)
})

When('移動先にイベント詳細ページを指定して初期登録ページを開く', async ({ page, ctx }) => {
  const redirect = `/circles/${ctx.circleId}/events/${ctx.eventId}`
  await page.goto(`${USER_APP_URL}/sign_up?redirect_url=${encodeURIComponent(redirect)}`)
})
