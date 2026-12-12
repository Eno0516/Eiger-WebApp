import { useUpdateDisplayName } from '@eiger/gen'
import { useErrorNotification } from '@eiger/shared/errors'
import { useAuth } from '@eiger/shared/hooks'
import { isValidDisplayName } from '../utils/displayName'

type SubmitOptions = {
  /** 更新成功時に呼ばれる。ログイン中ユーザーの ID を受け取る */
  onSuccess?: (userId: string) => void
}

// ログイン中ユーザーのニックネーム（display_name）を更新するフック。
// 失敗時はエラー通知まで行う。
export function useUpdateNickname() {
  const { user } = useAuth()
  const { notifyError } = useErrorNotification()
  const { mutate, isPending } = useUpdateDisplayName()

  /** 未ログイン・あだ名の規則（ひらがな 6 文字以内）に合わない場合は何もしない */
  const submit = (nickname: string, options?: SubmitOptions) => {
    if (!user || !isValidDisplayName(nickname)) return
    mutate(
      { id: user.userId, data: { display_name: nickname } },
      {
        onSuccess: () => options?.onSuccess?.(user.userId),
        onError: (err: unknown) => notifyError(err),
      },
    )
  }

  return { submit, isSubmitting: isPending }
}
