import { useNavigate, useParams } from 'react-router-dom'
import { CircleApplyForm, friendAddUrl, useApplyToCircle } from '@features/circle-apply'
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

  // 友だち追加 URL が未設定のときは、押しても飛べないリンクを出さない
  const addFriendHref = friendAddUrl(import.meta.env.VITE_LINE_OFFICIAL_ACCOUNT_URL as string | undefined)

  return (
    <div data-testid="circle-apply-page">
      <h2>サークルに申請する</h2>
      {friendRequired && (
        <p data-testid="friend-required">
          申請には公式 LINE の友だち追加が必要です。
          {addFriendHref ? (
            <a href={addFriendHref} target="_blank" rel="noreferrer">
              友だち追加する
            </a>
          ) : (
            <span>公式 LINE を友だち追加してください（案内リンクが未設定です。管理者にお問い合わせください）。</span>
          )}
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
