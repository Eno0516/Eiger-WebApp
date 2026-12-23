import { weekDays } from './week'

// 渡した日を含む月の、カレンダーに並べる日を週（月曜始まり）ごとに返す（端末のローカル時刻）。
// 1 日を含む週の月曜から、末日を含む週の日曜までなので、前後の月の日も入る。
export function monthWeeks(base: Date): Date[][] {
  const first = new Date(base.getFullYear(), base.getMonth(), 1)
  const last = new Date(base.getFullYear(), base.getMonth() + 1, 0)
  const weeks: Date[][] = []
  for (let monday = weekDays(first)[0]; monday <= last; ) {
    const week = weekDays(monday)
    weeks.push(week)
    monday = new Date(week[6].getFullYear(), week[6].getMonth(), week[6].getDate() + 1)
  }
  return weeks
}

// 月の見出し。「2026年12月」
export function formatMonth(month: Date): string {
  return `${month.getFullYear()}年${month.getMonth() + 1}月`
}
