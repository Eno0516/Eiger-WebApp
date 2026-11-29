import { useUpdateDisplayName } from '@eiger/gen'
import { useErrorNotification } from '@eiger/shared/errors'
import { useAuth } from '@eiger/shared/hooks'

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

  /** 未ログイン・空文字の場合は何もしない */
  const submit = (nickname: string, options?: SubmitOptions) => {
    if (!user || !nickname.trim()) return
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
