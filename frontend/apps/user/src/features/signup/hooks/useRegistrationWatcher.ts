import { useCallback, useEffect, useRef, useState } from 'react'
import { getUserById } from '@eiger/gen'
import { useAuth } from '@eiger/shared/hooks'

type Options = {
  /** true の間、ウィンドウにフォーカスが戻るたびに登録完了を確認する */
  watching: boolean
  /** 登録完了（is_registered = true）を検知したときに呼ばれる */
  onRegistered: () => void
}

// 初期登録の完了を検知するフック。
// - マウント時に 1 回確認する（登録済みユーザーが直接アクセスした場合のため）
// - watching が true の間は window.focus のたびに確認する（LIFF フォームのタブを閉じて戻ってきたとき）
export function useRegistrationWatcher({ watching, onRegistered }: Options) {
  const { user } = useAuth()
  const [checking, setChecking] = useState(false)
  const checkingRef = useRef(false)

  // 呼び出し側が毎回新しい関数を渡しても再購読しないように ref で保持する
  const onRegisteredRef = useRef(onRegistered)
  onRegisteredRef.current = onRegistered

  // GET /users/{id} の is_registered を確認する
  const checkRegistration = useCallback(async () => {
    if (checkingRef.current || !user) return
    checkingRef.current = true
    setChecking(true)
    try {
      const me = await getUserById(user.userId)
      if (me.is_registered) {
        onRegisteredRef.current()
      }
    } catch {
      // エラー時は静かに失敗する（ユーザーに再試行を促す）
    } finally {
      checkingRef.current = false
      setChecking(false)
    }
  }, [user])

  useEffect(() => {
    checkRegistration()
  }, []) // eslint-disable-line react-hooks/exhaustive-deps

  useEffect(() => {
    if (!watching) return
    const handleFocus = () => {
      checkRegistration()
    }
    window.addEventListener('focus', handleFocus)
    return () => window.removeEventListener('focus', handleFocus)
  }, [watching, checkRegistration])

  return { checking }
}
