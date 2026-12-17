import Alert from '@mui/material/Alert'
import Button from '@mui/material/Button'
import Stack from '@mui/material/Stack'
import Typography from '@mui/material/Typography'

import {
  MyReservations,
  MyWaitlist,
  ReservationForm,
  WeekCalendar,
  useWeekReservations,
  type CarHttpClient,
} from '../../features/reservation'

type Props = { circleId: string; client: CarHttpClient }

// 予約ページ: 週間カレンダーと予約フォーム（予約が重なったらキャンセル待ちを申請できる）。hooks / API の呼び出しはここだけで行う。
export function ReservationsPage({ circleId, client }: Props) {
  const {
    days, cars, reservations, mine, myWaitlist, loadError, createError, createNotice, canWaitlist, actionError, isSubmitting,
    create, waitlist, withdrawWaitlist, cancel, reschedule, start, returnCar, prevWeek, nextWeek,
  } = useWeekReservations(circleId, client)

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
          notice={createNotice}
          canWaitlist={canWaitlist}
          onSubmit={({ carId, start, end }) => void create(carId, start, end)}
          onWaitlist={({ carId, start, end }) => void waitlist(carId, start, end)}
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
      <MyWaitlist cars={cars} entries={myWaitlist} onWithdraw={(id) => void withdrawWaitlist(id)} />
    </Stack>
  )
}
