import Box from '@mui/material/Box'
import Table from '@mui/material/Table'
import TableBody from '@mui/material/TableBody'
import TableCell from '@mui/material/TableCell'
import TableHead from '@mui/material/TableHead'
import TableRow from '@mui/material/TableRow'
import Typography from '@mui/material/Typography'

import type { Car, Reservation } from '../types'
import { reservationsOnDay, timeLabelOnDay } from '../utils/week'

type Props = {
  /** 表示している月（その月のどの日でもよい） */
  month: Date
  /** monthWeeks で作った、カレンダーに並べる日（週ごと） */
  weeks: Date[][]
  cars: Car[]
  reservations: Reservation[]
}

const WEEKDAYS = ['月', '火', '水', '木', '金', '土', '日']

// 曜日を列、週を行にした月間の予約表。各日のマスに、車ごとの予約を時間帯で並べる。表示専用。
export function MonthCalendar({ month, weeks, cars, reservations }: Props) {
  if (cars.length === 0) {
    return <Typography color="text.secondary">このサークルには、まだ車が登録されていません</Typography>
  }

  return (
    <Box sx={{ overflowX: 'auto' }}>
      <Table size="small" sx={{ minWidth: 640, tableLayout: 'fixed' }}>
        <TableHead>
          <TableRow>
            {WEEKDAYS.map((w) => (
              <TableCell key={w} component="th" scope="col" align="center">
                {w}
              </TableCell>
            ))}
          </TableRow>
        </TableHead>
        <TableBody>
          {weeks.map((week) => (
            <TableRow key={week[0].toISOString()}>
              {week.map((d) => {
                const inMonth = d.getMonth() === month.getMonth()
                return (
                  <TableCell
                    key={d.toISOString()}
                    aria-label={`${d.getMonth() + 1}/${d.getDate()}`}
                    sx={{ verticalAlign: 'top', height: 88, px: 0.5, bgcolor: inMonth ? undefined : 'action.hover' }}
                  >
                    <Typography variant="caption" color={inMonth ? 'text.primary' : 'text.disabled'}>
                      {d.getDate()}
                    </Typography>
                    {cars.flatMap((car) =>
                      reservationsOnDay(reservations, car.id, d).map((r) => (
                        <Typography
                          key={`${car.id}-${r.id}`}
                          variant="caption"
                          display="block"
                          sx={{
                            bgcolor: r.status === 'in_use' ? 'warning.light' : 'primary.light',
                            color: 'common.white',
                            borderRadius: 1,
                            px: 0.5,
                            mb: 0.5,
                            lineHeight: 1.4,
                            wordBreak: 'break-all',
                          }}
                        >
                          {car.name} {timeLabelOnDay(r, d)}
                          {r.memberName && <span> {r.memberName}</span>}
                        </Typography>
                      )),
                    )}
                  </TableCell>
                )
              })}
            </TableRow>
          ))}
        </TableBody>
      </Table>
    </Box>
  )
}
