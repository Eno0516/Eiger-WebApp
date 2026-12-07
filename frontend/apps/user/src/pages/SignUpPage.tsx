import { useState } from 'react'
import { useNavigate, useSearchParams } from 'react-router-dom'
import { LiffFormLink, resolveRedirectUrl, useRegistrationWatcher } from '@features/signup'

/**
 * 初期登録ページ（/sign_up）。
 * LIFF フォームへ誘導し、タブを閉じた後の window.focus で登録完了を検知してリダイレクトする。
 */
export function SignUpPage() {
  const navigate = useNavigate()
  const [searchParams] = useSearchParams()
  const redirectUrl = resolveRedirectUrl(searchParams)

  const [formOpened, setFormOpened] = useState(false)
  const { checking } = useRegistrationWatcher({
    watching: formOpened,
    onRegistered: () => navigate(redirectUrl, { replace: true }),
  })

  return (
    <div data-testid="sign-up-page">
      <h2>初期登録</h2>
      <LiffFormLink onOpen={() => setFormOpened(true)} />
      {checking && <p>確認中...</p>}
      {formOpened && !checking && <p>フォームを送信したらタブを閉じてください。</p>}
    </div>
  )
}
