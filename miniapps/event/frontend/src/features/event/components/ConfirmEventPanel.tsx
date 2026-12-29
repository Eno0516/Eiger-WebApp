import { useState } from 'react'
import Alert from '@mui/material/Alert'
import Button from '@mui/material/Button'
import Stack from '@mui/material/Stack'

type Props = {
  confirmed: boolean
  isConfirming: boolean
  error?: string | null
  onConfirm: () => void
}

// イベントの確定(表示専用)。確定は取り消せないので、押してすぐには確定せず、確認を挟む。
export function ConfirmEventPanel({ confirmed, isConfirming, error, onConfirm }: Props) {
  const [asking, setAsking] = useState(false)

  if (confirmed) return <Alert severity="success">このイベントは確定しました</Alert>
  return (
    <Stack spacing={1} alignItems="flex-start">
      {error && <Alert severity="error">{error}</Alert>}
      {!asking && (
        <Button variant="outlined" onClick={() => setAsking(true)}>
          イベントを確定する
        </Button>
      )}
      {asking && (
        <>
          <Alert severity="warning">
            確定すると、申込・回答の変更・参加者の更新ができなくなります。元に戻せません。
          </Alert>
          <Stack direction="row" spacing={1}>
            <Button variant="contained" color="warning" disabled={isConfirming} onClick={onConfirm}>
              確定する
            </Button>
            <Button disabled={isConfirming} onClick={() => setAsking(false)}>
              やめる
            </Button>
          </Stack>
        </>
      )}
    </Stack>
  )
}
