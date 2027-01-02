import { useMemo, useState } from 'react'

import { monthWeeks } from '../utils/month'

// 表示する月（カレンダーに並べる週と、それを 1 列にした日）と、前の月・次の月への移動。API は使わない。
export function useMonth(today: () => Date = () => new Date()) {
  const [base, setBase] = useState(() => {
    const t = today()
    return new Date(t.getFullYear(), t.getMonth(), 1)
  })
  const weeks = useMemo(() => monthWeeks(base), [base])
  const days = useMemo(() => weeks.flat(), [weeks])

  // 月の 1 日を基準に動かす（31 日などから動かしても月を飛ばさない）。
  const shiftMonth = (months: number) => setBase((b) => new Date(b.getFullYear(), b.getMonth() + months, 1))

  return { month: base, weeks, days, prevMonth: () => shiftMonth(-1), nextMonth: () => shiftMonth(1) }
}
