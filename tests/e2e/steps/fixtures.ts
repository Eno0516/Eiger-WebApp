import { test as base, createBdd } from 'playwright-bdd'

/** 起動中のアプリの URL（docker compose / CI では環境変数で上書きする） */
export const USER_APP_URL = process.env.E2E_USER_URL ?? 'http://localhost:5173'
export const ADMIN_APP_URL = process.env.E2E_ADMIN_URL ?? 'http://localhost:5174'
export const API_URL = process.env.E2E_API_URL ?? 'http://localhost:8080'

/** E2E で使うユーザーの種類 */
export type E2EUser = 'new_user' | 'registered_user' | 'circle_admin'

type Fixtures = {
  /** @wip タグの付いたシナリオを fixme（未実装・実行しない）にする。自動で適用される */
  wipGuard: void
  /**
   * 1 つのシナリオの中で、ステップ間に値を受け渡すための入れ物。
   * 例: Given で作ったサークルの ID を When で使う（ctx.circleId）
   */
  ctx: Record<string, string>
  /**
   * E2E 用のログイン。実際の LINE は操作せず、トークンを localStorage に入れてから画面を開く。
   * TODO(エンジニア): E2E 環境だけで使えるトークン発行手段を用意する
   *   （例: E2E 用の JWT_SECRET で署名する／E2E 環境限定のエンドポイントで発行する）
   *   フロントは localStorage の TOKEN_KEY（packages/shared/src/api/httpClient.ts）を読む。
   */
  loginAs: (user: E2EUser) => Promise<void>
  /**
   * テストデータの準備。API を直接呼んでサークル・イベントなどを作る。
   * TODO(エンジニア): シナリオごとに DB を初期化する方法を決める
   */
  seed: {
    circle: () => Promise<{ circleId: string }>
    event: (circleId: string) => Promise<{ eventId: string }>
    participant: (eventId: string, status: 'applied' | 'confirmed' | 'rejected') => Promise<void>
  }
}

const notImplemented = (name: string) => () => {
  throw new Error(`${name} は未実装です（tests/e2e/steps/fixtures.ts）`)
}

export const test = base.extend<Fixtures>({
  wipGuard: [
    // eslint-disable-next-line no-empty-pattern
    async ({}, use, testInfo) => {
      testInfo.fixme(testInfo.tags.includes('@wip'), '実装中のシナリオ（@wip）')
      await use()
    },
    { auto: true },
  ],
  // eslint-disable-next-line no-empty-pattern
  ctx: async ({}, use) => {
    await use({})
  },
  loginAs: async ({ page }, use) => {
    await use(async (user) => {
      void page
      notImplemented(`loginAs('${user}')`)()
    })
  },
  // eslint-disable-next-line no-empty-pattern
  seed: async ({}, use) => {
    await use({
      circle: notImplemented('seed.circle'),
      event: notImplemented('seed.event'),
      participant: notImplemented('seed.participant'),
    })
  },
})

export const { Given, When, Then } = createBdd(test)
