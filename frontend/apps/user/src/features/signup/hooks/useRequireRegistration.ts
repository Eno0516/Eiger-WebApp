import { useEffect, useRef } from 'react'
import { getUserById } from '@eiger/gen'
import { useAuth } from '@eiger/shared/hooks'

type Options = {
  /** 初期登録がまだのときに呼ばれる（登録画面へ促す） */
  onUnregistered: () => void
}

// 初期登録を済ませていないユーザーを、操作の手前で検知するフック（マウント時に 1 回確認する）。
// 確認に失敗したときは何もしない。最終的な判定はサーバー側（申請 API の 403）が行う。
export function useRequireRegistration({ onUnregistered }: Options) {
  const { user } = useAuth()
  const onUnregisteredRef = useRef(onUnregistered)
  onUnregisteredRef.current = onUnregistered

  useEffect(() => {
    if (!user) return
    let cancelled = false
    getUserById(user.userId)
      .then((me) => {
        if (!cancelled && !me.is_registered) onUnregisteredRef.current()
      })
      .catch(() => {})
    return () => {
      cancelled = true
    }
  }, [user])
}
