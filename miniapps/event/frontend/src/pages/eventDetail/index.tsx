import Alert from '@mui/material/Alert'
import Button from '@mui/material/Button'
import Stack from '@mui/material/Stack'
import Typography from '@mui/material/Typography'

import { AnswerForm, ParticipantInfoView, useEventView, type EventHttpClient } from '../../features/event'

type Props = { eventId: string; client: EventHttpClient }

// 2026-12-24 → 2026/12/24
const formatDate = (date: string) => date.replace(/-/g, '/')

// イベントのページ(グループに共有する URL から開く)。見る人の状態で、見せる内容が変わる。
// hooks / API の呼び出しはここだけで行う。
export function EventDetailPage({ eventId, client }: Props) {
  const { view, failure, submitError, isSubmitting, updated, apply, updateAnswers } = useEventView(eventId, client)

  if (failure === 'not_member') {
    return (
      <Stack spacing={2} alignItems="flex-start">
        <Alert severity="info">
          このイベントは、サークルのメンバーだけが見られます。サークルへの参加申請が承認されると見られるようになります。
        </Alert>
        <Button href="/">ホームへ</Button>
      </Stack>
    )
  }
  if (failure === 'not_found') return <Alert severity="warning">イベントが見つかりません</Alert>
  if (failure === 'other') return <Alert severity="error">イベントを読み込めませんでした。時間をおいて再度お試しください。</Alert>
  if (!view) return <div role="status">Loading...</div>

  return (
    <Stack spacing={3}>
      <Stack spacing={1}>
        <Typography variant="h5" component="h1">
          {view.title}
        </Typography>
        <Typography color="text.secondary">{formatDate(view.date)}</Typography>
        {view.description && <Typography sx={{ whiteSpace: 'pre-wrap' }}>{view.description}</Typography>}
      </Stack>

      {view.confirmed && (
        <Alert severity="info">
          このイベントは確定しました。{view.state === 'not_applied' ? '申込は締め切られています。' : '申込や回答の変更はできません。'}
        </Alert>
      )}

      {view.state === 'not_applied' && !view.confirmed && (
        <AnswerForm
          questions={view.questions}
          initialAnswers={{}}
          submitLabel="参加希望"
          isSubmitting={isSubmitting}
          error={submitError}
          onSubmit={(a) => void apply(a)}
        />
      )}

      {view.state === 'applied' && <Alert severity="success">申請済み</Alert>}
      {view.state === 'confirmed' && <Alert severity="success">参加可</Alert>}
      {view.state === 'rejected' && <Alert severity="info">今回は見送りとなりました</Alert>}

      {/* 参加者限定の内容は、参加可のときだけ。サーバーが誤って返しても、他の状態では出さない。 */}
      {view.state === 'confirmed' && view.participant && <ParticipantInfoView info={view.participant} />}

      {(view.state === 'applied' || view.state === 'confirmed') && !view.confirmed && (
        <Stack spacing={1}>
          <Typography variant="h6" component="h2">
            回答
          </Typography>
          <AnswerForm
            questions={view.questions}
            initialAnswers={view.myAnswers}
            submitLabel="回答を修正する"
            isSubmitting={isSubmitting}
            error={submitError}
            onSubmit={(a) => void updateAnswers(a)}
          />
          {updated && <Alert severity="success">回答を修正しました</Alert>}
        </Stack>
      )}
    </Stack>
  )
}
