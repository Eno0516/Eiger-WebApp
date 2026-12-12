import { createHmac, randomUUID } from 'node:crypto'
import type { Page } from '@playwright/test'
import pg from 'pg'
import { test as base, createBdd } from 'playwright-bdd'

/** 起動中のアプリ・DB の接続先（docker compose / CI では環境変数で上書きする） */
export const USER_APP_URL = process.env.E2E_USER_URL ?? 'http://localhost:5173'
export const ADMIN_APP_URL = process.env.E2E_ADMIN_URL ?? 'http://localhost:5174'
const DATABASE_URL = process.env.E2E_DATABASE_URL ?? 'postgres://eiger:eiger_pass@localhost:5432/eiger_db'
/** バックエンドの JWT_SECRET_KEY と同じ値にする（docker-compose.dev.yml の既定値） */
const JWT_SECRET_KEY = process.env.E2E_JWT_SECRET_KEY ?? 'dev_secret_changeme'
/** フロントがトークンを保存する localStorage のキー（packages/shared/src/api/httpClient.ts） */
const TOKEN_KEY = 'auth_token'

/** E2E で使うユーザーの種類 */
export type E2EUser =
  | 'new_user' // LINE ログイン済みだが初期登録が終わっていない
  | 'registered_user' // 初期登録済みの一般ユーザー
  | 'circle_admin' // ctx.circleId のサークルの管理者
  | 'system_admin' // システム管理者（サークルの作成などができる）

export type ParticipantStatus = 'applied' | 'confirmed' | 'rejected'

type Seed = {
  user: (kind: E2EUser) => Promise<{ userId: string }>
  circle: () => Promise<{ circleId: string }>
  circleMember: (circleId: string, userId: string, role: 'visitor' | 'member' | 'admin') => Promise<void>
  event: (circleId: string) => Promise<{ eventId: string }>
  participant: (eventId: string, userId: string, status: ParticipantStatus) => Promise<void>
  /** イベントを確定済みにする（confirmed_at を入れる） */
  confirmEvent: (eventId: string) => Promise<void>
}

type Fixtures = {
  /** @wip タグの付いたシナリオを fixme（未実装・実行しない）にする。自動で適用される */
  wipGuard: void
  /**
   * 1 つのシナリオの中で、ステップ間に値を受け渡すための入れ物。
   * 例: Given で作ったサークルの ID を When で使う（ctx.circleId）
   */
  ctx: Record<string, string>
  /** テストデータを DB に直接作る。シナリオの終わりに、作ったものはすべて消す */
  seed: Seed
  /** 指定したユーザーとしてログインした状態で、page を開けるようにする */
  signInAs: (page: Page, userId: string, isSystemAdmin?: boolean) => Promise<void>
  /** ユーザーを作って、そのユーザーとしてログインする。ctx.userId に ID を入れる */
  loginAs: (kind: E2EUser) => Promise<{ userId: string }>
}

type WorkerFixtures = {
  db: pg.Pool
}

/** バックエンド（backend/pkg/jwt）と同じ形式の JWT を作る：HS256、user_id・is_system_admin・jti・exp */
function signToken(userId: string, isSystemAdmin: boolean): string {
  const encode = (v: object) => Buffer.from(JSON.stringify(v)).toString('base64url')
  const header = encode({ alg: 'HS256', typ: 'JWT' })
  const payload = encode({
    user_id: userId,
    is_system_admin: isSystemAdmin,
    jti: randomUUID(),
    exp: Math.floor(Date.now() / 1000) + 60 * 60,
  })
  const signature = createHmac('sha256', JWT_SECRET_KEY).update(`${header}.${payload}`).digest('base64url')
  return `${header}.${payload}.${signature}`
}

export const test = base.extend<Fixtures, WorkerFixtures>({
  wipGuard: [
    // eslint-disable-next-line no-empty-pattern
    async ({}, use, testInfo) => {
      testInfo.fixme(testInfo.tags.includes('@wip'), '実装中のシナリオ（@wip）')
      await use()
    },
    { auto: true },
  ],

  db: [
    // eslint-disable-next-line no-empty-pattern
    async ({}, use) => {
      const pool = new pg.Pool({ connectionString: DATABASE_URL })
      await use(pool)
      await pool.end()
    },
    { scope: 'worker' },
  ],

  // eslint-disable-next-line no-empty-pattern
  ctx: async ({}, use) => {
    await use({})
  },

  seed: async ({ db }, use) => {
    // 作ったユーザー・サークルを覚えておき、最後に消す（関連する行は ON DELETE CASCADE で消える）
    const userIds: string[] = []
    const circleIds: string[] = []
    const one = async (sql: string, params: unknown[]) => (await db.query(sql, params)).rows[0]

    await use({
      user: async (kind) => {
        const row = await one(
          `INSERT INTO users (line_user_id, is_system_admin, is_registered) VALUES ($1, $2, $3) RETURNING id`,
          [`e2e-${kind}-${randomUUID()}`, kind === 'system_admin', kind !== 'new_user'],
        )
        userIds.push(row.id)
        if (kind !== 'new_user') {
          // 初期登録が完了した状態（あだ名・大学・学部・学年が揃っている）にする。未完了だと /sign_up へ飛ばされる
          await db.query(
            `INSERT INTO user_profiles (user_id, display_name, university, faculty, grade) VALUES ($1, $2, $3, $4, $5)`,
            [row.id, 'いーつーいー', 'E2E大学', 'E2E学部', 'B1'],
          )
        }
        return { userId: row.id }
      },
      circle: async () => {
        const row = await one(`INSERT INTO circles (name, description) VALUES ($1, $2) RETURNING id`, [
          `E2E サークル ${randomUUID().slice(0, 8)}`,
          'E2E テスト用のサークル',
        ])
        circleIds.push(row.id)
        return { circleId: row.id }
      },
      circleMember: async (circleId, userId, role) => {
        await db.query(`INSERT INTO circle_members (circle_id, user_id, role) VALUES ($1, $2, $3)`, [
          circleId,
          userId,
          role,
        ])
      },
      event: async (circleId) => {
        const row = await one(
          `INSERT INTO events (circle_id, title, date, description, liff_url, line_group_url)
           VALUES ($1, $2, CURRENT_DATE + 7, $3, $4, $5) RETURNING id`,
          [circleId, 'E2E イベント', 'E2E テスト用のイベント', 'https://example.com/e2e-form', 'https://line.me/R/ti/g/e2e'],
        )
        return { eventId: row.id }
      },
      participant: async (eventId, userId, status) => {
        await db.query(`INSERT INTO event_participants (event_id, user_id, status) VALUES ($1, $2, $3)`, [
          eventId,
          userId,
          status,
        ])
      },
      confirmEvent: async (eventId) => {
        await db.query(`UPDATE events SET confirmed_at = now() WHERE id = $1`, [eventId])
      },
    })

    // 画面から作ったサークル（名前が "E2E " で始まる）もあわせて消す
    await db.query(`DELETE FROM circles WHERE id = ANY($1::uuid[]) OR name LIKE 'E2E %'`, [circleIds])
    await db.query(`DELETE FROM users WHERE id = ANY($1::uuid[])`, [userIds])
  },

  signInAs: async ({}, use) => {
    await use(async (page, userId, isSystemAdmin = false) => {
      const token = signToken(userId, isSystemAdmin)
      await page.addInitScript(
        ([key, value]) => window.localStorage.setItem(key, value),
        [TOKEN_KEY, token] as const,
      )
    })
  },

  loginAs: async ({ page, seed, signInAs, ctx }, use) => {
    await use(async (kind) => {
      const { userId } = await seed.user(kind)
      if (kind === 'circle_admin') {
        if (!ctx.circleId) throw new Error('circle_admin でログインする前に「サークルにイベントがある」などでサークルを作ってください')
        await seed.circleMember(ctx.circleId, userId, 'admin')
      }
      await signInAs(page, userId, kind === 'system_admin')
      ctx.userId = userId
      return { userId }
    })
  },
})

export const { Given, When, Then } = createBdd(test)
