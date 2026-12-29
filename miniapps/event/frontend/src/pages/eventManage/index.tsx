import { useState } from 'react'
import Alert from '@mui/material/Alert'
import Stack from '@mui/material/Stack'
import Typography from '@mui/material/Typography'

import {
  AnnouncementPanel,
  ConfirmedMembers,
  ConfirmEventPanel,
  ParticipantTable,
  QuestionsEditor,
  QuestionsView,
  useAnnouncements,
  useConfirmEvent,
  useEventQuestions,
  useEventView,
  useParticipants,
  type EventHttpClient,
} from '../../features/event'

type Props = { eventId: string; client: EventHttpClient }

// イベントの管理(管理者のみ): 申込者の確認と、参加可・見送りの決定、イベントの質問の編集、イベントの確定。
// 権限はサーバーが判定する(管理者でなければ、一覧が返らず、理由を表示する)。hooks / API の呼び出しはここだけで行う。
export function EventManagePage({ eventId, client }: Props) {
  const list = useParticipants(eventId, client)
  const qs = useEventQuestions(eventId, client)
  const eventView = useEventView(eventId, client)
  const confirmation = useConfirmEvent(eventId, client)
  const announcements = useAnnouncements(eventId, client)
  const [selected, setSelected] = useState<string[]>([])

  const participants = list.participants
  const confirmed = eventView.view?.confirmed ?? false
  const toggle = (id: string) => setSelected((s) => (s.includes(id) ? s.filter((x) => x !== id) : [...s, id]))
  const toggleAll = () =>
    setSelected((s) => (participants && s.length < participants.length ? participants.map((p) => p.userId) : []))
  const decide = async (status: 'confirmed' | 'rejected') => {
    if (await list.decide(selected, status)) setSelected([])
  }
  const confirmEvent = async () => {
    if (await confirmation.confirm()) {
      setSelected([])
      await Promise.all([eventView.reload(), list.reload()])
    }
  }

  if (list.loadError) return <Alert severity="error">{list.loadError}</Alert>

  const locked = (participants?.length ?? 0) > 0
  return (
    <Stack spacing={3}>
      {eventView.view && (
        <Typography variant="h5" component="h1">
          {eventView.view.title}
        </Typography>
      )}
      {eventView.view && (
        <ConfirmEventPanel
          confirmed={confirmed}
          isConfirming={confirmation.isConfirming}
          error={confirmation.error}
          onConfirm={() => void confirmEvent()}
        />
      )}


      <Typography variant="h6" component="h2">
        LINE グループへの告知
      </Typography>
      {announcements.loadError && <Alert severity="error">{announcements.loadError}</Alert>}
      {announcements.data && (
        <AnnouncementPanel
          groupLinked={announcements.data.groupLinked}
          announcements={announcements.data.announcements}
          isBusy={announcements.isBusy}
          error={announcements.actionError}
          onSchedule={announcements.schedule}
          onReschedule={announcements.reschedule}
          onCancel={(id) => void announcements.cancel(id)}
        />
      )}

      <Typography variant="h6" component="h2">
        {confirmed ? '確定メンバー' : '申込者'}
      </Typography>
      {list.decideError && <Alert severity="error">{list.decideError}</Alert>}
      {participants && confirmed && <ConfirmedMembers participants={participants} />}
      {participants && !confirmed && (
        <ParticipantTable
          participants={participants}
          questions={qs.questions ?? []}
          selected={selected}
          isDeciding={list.isDeciding}
          onToggle={toggle}
          onToggleAll={toggleAll}
          onDecide={(status) => void decide(status)}
        />
      )}

      <Typography variant="h6" component="h2">
        イベントの質問
      </Typography>
      {qs.loadError && <Alert severity="error">{qs.loadError}</Alert>}
      {participants && qs.questions && (locked || confirmed) && (
        <>
          <Alert severity="info">
            {confirmed ? '確定済みのため、質問は変更できません。' : '申込が入っているため、質問は変更できません。'}
          </Alert>
          <QuestionsView questions={qs.questions} />
        </>
      )}
      {participants && qs.questions && !locked && !confirmed && (
        <>
          <QuestionsEditor questions={qs.questions} isSaving={qs.isSaving} error={qs.saveError} onSave={(q) => void qs.save(q)} />
          {qs.saved && <Alert severity="success">保存しました</Alert>}
        </>
      )}
    </Stack>
  )
}
