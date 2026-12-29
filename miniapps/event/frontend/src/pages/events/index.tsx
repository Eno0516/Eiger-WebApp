import Alert from '@mui/material/Alert'
import Stack from '@mui/material/Stack'
import Typography from '@mui/material/Typography'

import {
  EventForm,
  EventList,
  QuestionsEditor,
  useDefaultQuestions,
  useEvents,
  type EventHttpClient,
} from '../../features/event'

type Props = { circleId: string; client: EventHttpClient; isAdmin: boolean }

// イベントのページ: 一覧(メンバー全員)と、作成・標準の質問の設定(管理者のみ)。hooks / API の呼び出しはここだけで行う。
export function EventsPage({ circleId, client, isAdmin }: Props) {
  const { events, loadError, createError, isSubmitting, create } = useEvents(circleId, client)
  const defaults = useDefaultQuestions(circleId, client, isAdmin)

  return (
    <Stack spacing={3}>
      {loadError && <Alert severity="error">{loadError}</Alert>}
      <EventList events={events} showManage={isAdmin} />
      {isAdmin && (
        <>
          <Typography variant="h6" component="h2">
            イベントを作成
          </Typography>
          <EventForm isSubmitting={isSubmitting} error={createError} onSubmit={(input) => void create(input)} />
          <Typography variant="h6" component="h2">
            標準の質問
          </Typography>
          <Typography variant="body2" color="text.secondary">
            イベントを作るとき、ここで設定した質問がそのイベントの質問になります。
          </Typography>
          {defaults.loadError && <Alert severity="error">{defaults.loadError}</Alert>}
          {defaults.questions && (
            <QuestionsEditor
              questions={defaults.questions}
              isSaving={defaults.isSaving}
              error={defaults.saveError}
              onSave={(q) => void defaults.save(q)}
            />
          )}
          {defaults.saved && <Alert severity="success">保存しました</Alert>}
        </>
      )}
    </Stack>
  )
}
