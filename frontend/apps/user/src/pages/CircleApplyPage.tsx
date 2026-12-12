import { useNavigate, useParams } from 'react-router-dom'
import { CircleApplyForm, useApplyToCircle } from '@features/circle-apply'

/**
 * サークル申請ページ（/circles/:circleId/apply）。
 * 本名・学籍番号は GAS（Circle Sheet）へ、申請そのものはバックエンド（app DB）へ送る。
 */
export function CircleApplyPage() {
  const navigate = useNavigate()
  const { circleId = '' } = useParams()
  const { submit, isSubmitting } = useApplyToCircle(circleId)

  return (
    <div data-testid="circle-apply-page">
      <h2>サークルに申請する</h2>
      <CircleApplyForm
        isSubmitting={isSubmitting}
        onSubmit={async (input) => {
          if (await submit(input)) navigate(`/club_page/${circleId}`, { replace: true })
        }}
      />
    </div>
  )
}
