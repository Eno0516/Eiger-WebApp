// サークルのランチャーに並べるミニアプリ
export type LauncherApp = {
  id: string
  name: string
  description: string
  /** false のあいだは「準備中」と表示して開けない */
  available: boolean
}
