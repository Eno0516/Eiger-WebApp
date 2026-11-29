import { expect } from '@playwright/test'
import { Given, When, Then, ADMIN_APP_URL } from '../fixtures'
import { TID } from '../testids'

Given('参加申請中のユーザーがいる', async ({ seed, ctx }) => {
  // TODO(Copilot): 申請者は registered_user にする（最後の Then でそのユーザーとしてログインし直すため）
  await seed.participant(ctx.eventId, 'applied')
})

When('参加者管理画面で申請中のユーザーを参加にして確定する', async ({ page, ctx }) => {
  await page.goto(`${ADMIN_APP_URL}/admin/circles/${ctx.circleId}/events/${ctx.eventId}`)
  // TODO(Copilot): 申請者の行を data-user-id で特定する
  await page.getByTestId(TID.participantRow).first().getByTestId(TID.participantStatusSelect).selectOption('confirmed')
  await page.getByTestId(TID.eventConfirmButton).click()
})

Then('確定ボタンが押せなくなる', async ({ page }) => {
  await expect(page.getByTestId(TID.eventConfirmButton)).toBeDisabled()
})

Then('そのユーザーのイベント詳細ページに LINE グループへのリンクが表示される', async ({ page, ctx }) => {
  // TODO(Copilot): 新しいブラウザコンテキストで registered_user としてログインし直してから開く
  void page
  void ctx
  // 中身が空のまま @wip を外しても成功扱いにならないよう、実装するまで失敗させる
  throw new Error('未実装のステップです')
})
