import type { Reservation } from '../types'

const DAY_MS = 24 * 60 * 60 * 1000

function startOfDay(d: Date): Date {
  return new Date(d.getFullYear(), d.getMonth(), d.getDate())
}

// 渡した日を含む週の、月曜 0:00 から日曜 0:00 までの 7 日を返す（端末のローカル時刻）。
export function weekDays(base: Date): Date[] {
  const day = startOfDay(base)
  const sinceMonday = (day.getDay() + 6) % 7
  const monday = new Date(day.getFullYear(), day.getMonth(), day.getDate() - sinceMonday)
  return Array.from({ length: 7 }, (_, i) => new Date(monday.getFullYear(), monday.getMonth(), monday.getDate() + i))
}

// その車の、その日にかかる予約を開始の早い順に返す。キャンセル済みは含めない。
export function reservationsOnDay(reservations: Reservation[], carId: string, day: Date): Reservation[] {
  const dayStart = startOfDay(day).getTime()
  const dayEnd = new Date(day.getFullYear(), day.getMonth(), day.getDate() + 1).getTime()
  return reservations
    .filter((r) => r.carId === carId && r.status !== 'cancelled')
    .filter((r) => new Date(r.start).getTime() < dayEnd && new Date(r.end).getTime() > dayStart)
    .sort((a, b) => new Date(a.start).getTime() - new Date(b.start).getTime())
}

const pad = (n: number) => String(n).padStart(2, '0')

// その日の範囲に切り取った「HH:mm–HH:mm」。日をまたぐ予約は 00:00 / 24:00 で区切る。
export function timeLabelOnDay(r: Reservation, day: Date): string {
  const dayStart = startOfDay(day).getTime()
  const dayEnd = dayStart + DAY_MS
  const start = Math.max(new Date(r.start).getTime(), dayStart)
  const end = Math.min(new Date(r.end).getTime(), dayEnd)
  const fmt = (ms: number) => {
    if (ms === dayEnd && end === dayEnd) return '24:00'
    const d = new Date(ms)
    return `${pad(d.getHours())}:${pad(d.getMinutes())}`
  }
  return `${fmt(start)}–${fmt(end)}`
}

// 表示する週の取得範囲。初日 0:00 から、最終日の翌日 0:00 まで。
export function weekRange(days: Date[]): { from: Date; to: Date } {
  const last = days[days.length - 1]
  return { from: days[0], to: new Date(last.getFullYear(), last.getMonth(), last.getDate() + 1) }
}

// 週の見出し。「12/14 – 12/20」
export function formatWeekRange(days: Date[]): string {
  const f = (d: Date) => `${d.getMonth() + 1}/${d.getDate()}`
  return `${f(days[0])} – ${f(days[days.length - 1])}`
}
