import { useCallback } from 'react'
import { getUserById } from '@eiger/gen'
import { useAuth } from '@eiger/shared/hooks'

// 操作の直前に「初期登録を済ませているか」を確認する関数を返す。
// 確認に失敗したときは true（通す）。最終的な判定はサーバー側（申請 API の 403）が行う。
export function useEnsureRegistered() {
  const { user } = useAuth()
  return useCallback(async (): Promise<boolean> => {
    if (!user) return true
    try {
      const me = await getUserById(user.userId)
      return me.is_registered
    } catch {
      return true
    }
  }, [user])
}
