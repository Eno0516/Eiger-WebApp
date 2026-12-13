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
  days: Date[]
  cars: Car[]
  reservations: Reservation[]
}

const WEEKDAYS = ['日', '月', '火', '水', '木', '金', '土']
const dayLabel = (d: Date) => `${d.getMonth() + 1}/${d.getDate()}（${WEEKDAYS[d.getDay()]}）`

// 車を行、日付を列にした週間の予約表。表示専用。
export function WeekCalendar({ days, cars, reservations }: Props) {
  if (cars.length === 0) {
    return <Typography color="text.secondary">このサークルには、まだ車が登録されていません</Typography>
  }

  return (
    <Box sx={{ overflowX: 'auto' }}>
      <Table size="small" sx={{ minWidth: 720 }}>
        <TableHead>
          <TableRow>
            <TableCell component="th" scope="col">車</TableCell>
            {days.map((d) => (
              <TableCell key={d.toISOString()} component="th" scope="col">
                {dayLabel(d)}
              </TableCell>
            ))}
          </TableRow>
        </TableHead>
        <TableBody>
          {cars.map((car) => (
            <TableRow key={car.id}>
              <TableCell component="th" scope="row">
                {car.name}
                <Typography variant="caption" display="block" color="text.secondary">
                  {car.plateNumber}
                </Typography>
              </TableCell>
              {days.map((d) => (
                <TableCell key={d.toISOString()} sx={{ verticalAlign: 'top' }}>
                  {reservationsOnDay(reservations, car.id, d).map((r) => (
                    <Typography
                      key={r.id}
                      variant="caption"
                      display="block"
                      sx={{
                        bgcolor: r.status === 'in_use' ? 'warning.light' : 'primary.light',
                        color: 'common.white',
                        borderRadius: 1,
                        px: 0.5,
                        mb: 0.5,
                      }}
                    >
                      {timeLabelOnDay(r, d)}
                      {r.memberName && <span> {r.memberName}</span>}
                    </Typography>
                  ))}
                </TableCell>
              ))}
            </TableRow>
          ))}
        </TableBody>
      </Table>
    </Box>
  )
}
