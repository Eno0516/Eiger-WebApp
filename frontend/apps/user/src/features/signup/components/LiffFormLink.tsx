interface LiffFormLinkProps {
  /** フォームを開いたことを親に通知するコールバック */
  onOpen?: () => void
}

/**
 * 初期登録 LIFF フォームを新規タブで開くボタン。
 * window.focus による完了検知は親コンポーネント（SignUpPage）が担う。
 */
export function LiffFormLink({ onOpen }: LiffFormLinkProps) {
  const liffFormUrl = import.meta.env.VITE_LIFF_SIGNUP_FORM_URL as string | undefined

  const handleClick = () => {
    window.open(liffFormUrl, '_blank', 'noopener,noreferrer')
    onOpen?.()
  }

  return (
    <div>
      <p>
        下のボタンから登録フォームを開き、必要事項を入力してください。
        <br />
        送信が完了したら、フォームのタブを閉じてこの画面に戻ってください。
      </p>
      {!liffFormUrl && (
        <p role="alert">フォームのURLが設定されていません。管理者にお問い合わせください。</p>
      )}
      <button type="button" onClick={handleClick} disabled={!liffFormUrl}>
        登録フォームを開く
      </button>
    </div>
  )
}
