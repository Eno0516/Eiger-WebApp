import { getGetUserByIdQueryKey, useGetUserById } from '@eiger/gen'
import { useAuth } from '@eiger/shared/hooks'

/**
 * - loading: 取得中
 * - registered: 初期登録が完了している（必須項目も揃っている）
 * - unregistered: 未登録、または必須項目が欠けている（/sign_up で入力させる）
 * - unknown: 取得に失敗した（画面は止めない。登録の強制はバックエンドの 403 が行う）
 */
export type RegistrationStatus = 'loading' | 'registered' | 'unregistered' | 'unknown'

// ログイン中ユーザーの GET /users/{id} から登録状況を調べるフック。
// SignUp 成功時に useSignUp がこのクエリを無効化するので、登録直後はすぐ registered になる。
export function useRegistrationStatus(): RegistrationStatus {
  const { user } = useAuth()
  const userId = user?.userId ?? ''
  const { data, isPending, isError } = useGetUserById(userId, {
    query: { enabled: !!user, queryKey: getGetUserByIdQueryKey(userId) },
  })

  if (!user || isPending) return 'loading'
  if (isError) return 'unknown'
  return data.is_registered ? 'registered' : 'unregistered'
}
