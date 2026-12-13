import Alert from '@mui/material/Alert'
import Stack from '@mui/material/Stack'
import Typography from '@mui/material/Typography'

import { CarLocations, LocationReportForm, useCarLocations } from '../../features/location'
import type { CarHttpClient } from '../../features/reservation'

type Props = { circleId: string; client: CarHttpClient }

// 位置共有ページ: 車ごとの最新の位置と、利用中の車の位置申告。hooks / API の呼び出しはここだけで行う。
export function LocationsPage({ circleId, client }: Props) {
  const { cars, locations, inUse, loadError, reportError, isSubmitting, report } = useCarLocations(circleId, client)

  return (
    <Stack spacing={3}>
      {loadError && <Alert severity="error">{loadError}</Alert>}
      {inUse.length > 0 && (
        <Stack spacing={2}>
          <Typography variant="h6" component="h2">
            位置を共有する
          </Typography>
          {inUse.map((r) => (
            <LocationReportForm
              key={r.id}
              carName={cars.find((c) => c.id === r.carId)?.name ?? '（不明な車）'}
              error={reportError}
              isSubmitting={isSubmitting}
              onSubmit={(input) => void report(r.id, input)}
            />
          ))}
        </Stack>
      )}
      <CarLocations cars={cars} locations={locations} />
    </Stack>
  )
}
