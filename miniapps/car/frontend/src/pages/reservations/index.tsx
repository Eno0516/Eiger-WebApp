import Alert from '@mui/material/Alert'
import Button from '@mui/material/Button'
import Stack from '@mui/material/Stack'
import Typography from '@mui/material/Typography'

import {
  MyReservations,
  ReservationForm,
  WeekCalendar,
  useReservationActions,
  useWeekReservations,
  type CarHttpClient,
} from '../../features/reservation'

type Props = { circleId: string; client: CarHttpClient }

// 予約ページ: 週間カレンダーと予約フォーム。hooks / API の呼び出しはここだけで行う。
export function ReservationsPage({ circleId, client }: Props) {
  const {
    days, cars, reservations, mine, loadError, createError, isSubmitting,
    create, prevWeek, nextWeek, reload,
  } = useWeekReservations(circleId, client)
  const { actionError, cancel, reschedule, start, returnCar } = useReservationActions(client, { onChanged: reload })

  return (
    <Stack spacing={3}>
      {loadError && <Alert severity="error">{loadError}</Alert>}
      <Stack direction="row" spacing={2} alignItems="center">
        <Button onClick={prevWeek}>前の週</Button>
        <Typography>
          {days[0].getMonth() + 1}/{days[0].getDate()} – {days[6].getMonth() + 1}/{days[6].getDate()}
        </Typography>
        <Button onClick={nextWeek}>次の週</Button>
      </Stack>
      <WeekCalendar days={days} cars={cars} reservations={reservations} />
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
