import { expect } from '@playwright/test'
import { When, Then, ADMIN_APP_URL } from '../fixtures'
import { TID } from '../testids'

When('サークル一覧でサークルを作成する', async ({ page, ctx }) => {
  ctx.circleName = `E2E サークル ${Date.now()}`
  await page.goto(`${ADMIN_APP_URL}/admin/circles`)
  await page.getByTestId(TID.circleCreateButton).click()
  await page.getByTestId(TID.circleFormName).fill(ctx.circleName)
  await page.getByTestId(TID.circleFormDescription).fill('E2E テスト用のサークル')
  await page.getByTestId(TID.circleFormApplicationFormUrl).fill('https://example.com/form')
  await page.getByTestId(TID.circleFormSpreadsheetId).fill('e2e-spreadsheet')
  await page.getByTestId(TID.circleFormSubmit).click()
})

Then('作成したサークルが一覧に表示される', async ({ page, ctx }) => {
  await expect(page.getByTestId(TID.circleListItem).filter({ hasText: ctx.circleName })).toBeVisible()
})
