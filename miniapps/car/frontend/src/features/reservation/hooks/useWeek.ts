import { useMemo, useState } from 'react'

import { weekDays } from '../utils/week'

// 表示する週（月曜始まりの 7 日）と、前の週・次の週への移動。API は使わない。
export function useWeek(today: () => Date = () => new Date()) {
  const [base, setBase] = useState(today)
  const days = useMemo(() => weekDays(base), [base])

  const shiftWeek = (weeks: number) =>
    setBase((b) => new Date(b.getFullYear(), b.getMonth(), b.getDate() + weeks * 7))

  return { days, prevWeek: () => shiftWeek(-1), nextWeek: () => shiftWeek(1) }
}
