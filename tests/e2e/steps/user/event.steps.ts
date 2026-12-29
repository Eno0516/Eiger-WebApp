import { When, USER_APP_URL } from '../fixtures'

// グループに共有するイベントの URL(イベントミニアプリのページ)
When('イベント詳細ページを開く', async ({ page, ctx }) => {
  await page.goto(`${USER_APP_URL}/events/${ctx.eventId}`)
})
