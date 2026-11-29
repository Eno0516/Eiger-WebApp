import { expect } from '@playwright/test'
import { When, Then, ADMIN_APP_URL } from '../fixtures'
import { TID } from '../testids'

When('サークル一覧でサークルを作成する', async ({ page, ctx }) => {
  ctx.circleName = `E2E サークル ${Date.now()}`
  await page.goto(`${ADMIN_APP_URL}/admin/circles`)
  await page.getByTestId(TID.circleCreateButton).click()
  const form = page.getByTestId(TID.circleForm)
  // TODO(Copilot): CreateCircleForm の入力欄に name 属性 or data-testid を付けて入力する
  //   （サークル名に ctx.circleName、説明・申込フォーム URL・スプレッドシート ID も入れる）
  await form.locator('button[type="submit"]').click()
})

Then('作成したサークルが一覧に表示される', async ({ page, ctx }) => {
  await expect(page.getByTestId(TID.circleListItem).filter({ hasText: ctx.circleName })).toBeVisible()
})
