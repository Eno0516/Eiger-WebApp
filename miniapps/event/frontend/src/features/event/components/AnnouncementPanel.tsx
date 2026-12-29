import { useState } from 'react'
import Alert from '@mui/material/Alert'
import Button from '@mui/material/Button'
import List from '@mui/material/List'
import ListItem from '@mui/material/ListItem'
import Stack from '@mui/material/Stack'
import TextField from '@mui/material/TextField'
import Typography from '@mui/material/Typography'

import type { Announcement, AnnouncementStatus } from '../types'

type Props = {
  groupLinked: boolean
  announcements: Announcement[]
  isBusy: boolean
  error?: string | null
  onSchedule: (local: string) => Promise<boolean>
  onReschedule: (id: string, local: string) => Promise<boolean>
  onCancel: (id: string) => void
}

const STATUS_LABELS: Record<AnnouncementStatus, string> = { scheduled: '送信待ち', sent: '送信済み', cancelled: '取り消し済み', failed: '送信失敗' }

const formatDateTime = (iso: string) => new Date(iso).toLocaleString('ja-JP', { dateStyle: 'medium', timeStyle: 'short' })

// LINE グループへの告知の予約(表示専用)。入力中の値だけを持ち、予約の実行と一覧の取得は呼び出し側が行う。
export function AnnouncementPanel({ groupLinked, announcements, isBusy, error, onSchedule, onReschedule, onCancel }: Props) {
  const [when, setWhen] = useState('')
  const [editingId, setEditingId] = useState<string | null>(null)
  const [editWhen, setEditWhen] = useState('')

  const schedule = async () => {
    if (await onSchedule(when)) setWhen('')
  }
  const reschedule = async (id: string) => {
    if (await onReschedule(id, editWhen)) {
      setEditingId(null)
      setEditWhen('')
    }
  }

  return (
    <Stack spacing={2}>
      {!groupLinked && (
        <Alert severity="warning">
          サークルの LINE グループが連携されていません。公式 LINE を招待したグループで「連携」と送ると、告知を予約できます。
        </Alert>
      )}
      {error && <Alert severity="error">{error}</Alert>}

      {announcements.length === 0 ? (
        <Typography color="text.secondary">告知の予約はありません</Typography>
      ) : (
        <List aria-label="告知の予約" dense disablePadding>
          {announcements.map((a) => (
            <ListItem key={a.id} disableGutters>
              <Stack spacing={1} sx={{ width: '100%' }}>
                <Typography>
                  {formatDateTime(a.scheduledAt)}({STATUS_LABELS[a.status]})
                </Typography>
                {a.status === 'scheduled' && editingId !== a.id && (
                  <Stack direction="row" spacing={1}>
                    <Button size="small" disabled={isBusy} onClick={() => setEditingId(a.id)}>
                      日時を変える
                    </Button>
                    <Button size="small" color="error" disabled={isBusy} onClick={() => onCancel(a.id)}>
                      取り消す
                    </Button>
                  </Stack>
                )}
                {editingId === a.id && (
                  <Stack direction="row" spacing={1} alignItems="center">
                    <TextField
                      size="small"
                      type="datetime-local"
                      label="新しい送信日時"
                      value={editWhen}
                      onChange={(e) => setEditWhen(e.target.value)}
                      InputLabelProps={{ shrink: true }}
                    />
                    <Button variant="contained" size="small" disabled={isBusy || editWhen === ''} onClick={() => void reschedule(a.id)}>
                      変更する
                    </Button>
                    <Button size="small" disabled={isBusy} onClick={() => setEditingId(null)}>
                      やめる
                    </Button>
                  </Stack>
                )}
              </Stack>
            </ListItem>
          ))}
        </List>
      )}

      <Stack direction="row" spacing={1} alignItems="center">
        <TextField
          size="small"
          type="datetime-local"
          label="送信日時"
          value={when}
          disabled={!groupLinked}
          onChange={(e) => setWhen(e.target.value)}
          InputLabelProps={{ shrink: true }}
        />
        <Button variant="contained" disabled={!groupLinked || isBusy || when === ''} onClick={() => void schedule()}>
          予約する
        </Button>
      </Stack>
    </Stack>
  )
}
