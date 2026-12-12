import { useNavigate, useParams } from 'react-router-dom'
import { CircleApplyForm, useApplyToCircle } from '@features/circle-apply'
import { useRequireRegistration } from '@features/signup'

/**
 * サークル申請ページ（/circles/:circleId/apply）。
 * 本名・学籍番号は GAS（Circle Sheet）へ、申請そのものはバックエンド（app DB）へ送る。
 */
export function CircleApplyPage() {
  const navigate = useNavigate()
  const { circleId = '' } = useParams()
  const { submit, isSubmitting, friendRequired } = useApplyToCircle(circleId)
  // 初期登録がまだなら、先に登録してもらい、終わったらこのページへ戻す
  useRequireRegistration({
    onUnregistered: () =>
      navigate(`/sign_up?redirect_url=${encodeURIComponent(`/circles/${circleId}/apply`)}`, { replace: true }),
  })

  return (
    <div data-testid="circle-apply-page">
      <h2>サークルに申請する</h2>
      {friendRequired && (
        <p data-testid="friend-required">
          申請には公式 LINE の友だち追加が必要です。
          <a href={import.meta.env.VITE_LINE_OFFICIAL_ACCOUNT_URL as string} target="_blank" rel="noreferrer">
            友だち追加する
          </a>
        </p>
      )}
      <CircleApplyForm
        isSubmitting={isSubmitting}
        onSubmit={async (input) => {
          if (await submit(input)) navigate(`/club_page/${circleId}`, { replace: true })
        }}
      />
    </div>
  )
}
