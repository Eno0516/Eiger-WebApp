import type { LauncherApp } from '../types'

// 仮のミニアプリ一覧。
// TODO: miniapps の registry（manifest を 1 か所で登録する仕組み）ができたら、そこから取得する。
export const PLACEHOLDER_APPS: LauncherApp[] = [
  { id: 'car', name: '車の予約', description: 'サークルの車を予約する', available: false },
  { id: 'schedule', name: 'スケジュール', description: '練習や行事の予定を見る', available: false },
  { id: 'accounting', name: '会計', description: '会費や立替を管理する', available: false },
]
