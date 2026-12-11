// ログイン画面のレイアウト（管理者が選ぶ）
export const LOGIN_LAYOUTS = ['centered', 'split', 'hero'] as const
export type LoginLayout = (typeof LOGIN_LAYOUTS)[number]

// ホーム画面のレイアウト（管理者が選ぶ）
export const HOME_LAYOUTS = ['cards', 'list', 'compact'] as const
export type HomeLayout = (typeof HOME_LAYOUTS)[number]

// 管理者が設定するブランド設定。
// 将来は管理画面から API 経由で保存する想定で、画面側はこの型だけを見る。
export type BrandingConfig = {
  appName: string
  tagline: string
  /** ロゴ画像の URL。未設定なら appName の頭文字を表示する */
  logoUrl: string | null
  /** ファビコンの URL。未設定ならアプリ標準のものを使う */
  faviconUrl: string | null
  /** メインカラー（#RRGGBB） */
  primaryColor: string
  loginLayout: LoginLayout
  homeLayout: HomeLayout
}
