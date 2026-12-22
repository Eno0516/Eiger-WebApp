import Alert from '@mui/material/Alert'
import Button from '@mui/material/Button'
import Stack from '@mui/material/Stack'
import Typography from '@mui/material/Typography'

import {
  MyReservations,
  ReservationForm,
  MonthCalendar,
  useMonthReservations,
  type CarHttpClient,
} from '../../features/reservation'

type Props = { circleId: string; client: CarHttpClient }

// 予約ページ: 月間カレンダーと予約フォーム。hooks / API の呼び出しはここだけで行う。
export function ReservationsPage({ circleId, client }: Props) {
  const {
    month, weeks, cars, reservations, mine, loadError, createError, actionError, isSubmitting,
    create, cancel, reschedule, start, returnCar, prevMonth, nextMonth,
  } = useMonthReservations(circleId, client)

  return (
    <Stack spacing={3}>
      {loadError && <Alert severity="error">{loadError}</Alert>}
      <Stack direction="row" spacing={2} alignItems="center">
        <Button onClick={prevMonth}>前の月</Button>
        <Typography>
          {month.getFullYear()}年{month.getMonth() + 1}月
        </Typography>
        <Button onClick={nextMonth}>次の月</Button>
      </Stack>
      <MonthCalendar month={month} weeks={weeks} cars={cars} reservations={reservations} />
      {cars.length > 0 && (
        <ReservationForm
          cars={cars}
          isSubmitting={isSubmitting}
          error={createError}
          onSubmit={({ carId, start, end }) => void create(carId, start, end)}
        />
      )}
      <MyReservations
        cars={cars}
        reservations={mine}
        error={actionError}
        onCancel={(id) => void cancel(id)}
        onReschedule={(id, start, end) => void reschedule(id, start, end)}
        onStart={(id) => void start(id)}
        onReturn={(id, input) => void returnCar(id, input)}
      />
    </Stack>
  )
}
