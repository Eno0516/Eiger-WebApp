import { useNavigate, useSearchParams } from 'react-router-dom'
import { SignUpForm, resolveRedirectUrl, useRegistrationWatcher, useSignUp } from '@features/signup'

/**
 * 初期登録ページ（/sign_up）。
 * 本名・学籍番号は GAS（Global Sheet）へ、それ以外はバックエンド（app DB）へ送る。
 */
export function SignUpPage() {
  const navigate = useNavigate()
  const [searchParams] = useSearchParams()
  const redirectUrl = resolveRedirectUrl(searchParams)
  const { submit, isSubmitting } = useSignUp()
  // 登録済みのユーザーが直接開いたときは遷移先へ戻す
  useRegistrationWatcher({ watching: false, onRegistered: () => navigate(redirectUrl, { replace: true }) })

  return (
    <div data-testid="sign-up-page">
      <h2>初期登録</h2>
      <SignUpForm
        isSubmitting={isSubmitting}
        onSubmit={async (input) => {
          if (await submit(input)) navigate(redirectUrl, { replace: true })
        }}
      />
    </div>
  )
}
