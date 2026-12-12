import { useState } from 'react'
import { useQueryClient } from '@tanstack/react-query'
import { getGetUserByIdQueryKey, useSignup } from '@eiger/gen'
import type { Grade } from '../utils/grades'
import { useErrorNotification } from '@eiger/shared/errors'
import { useAuth } from '@eiger/shared/hooks'

export type SignUpInput = {
  /** 部内あだ名 */
  displayName: string
  university: string
  faculty: string
  grade: Grade
}

// 初期登録（app DB に置いてよい項目のみ）。本名・学籍番号はここでは扱わない（サークル申請時に GAS へ送る）。
// 成功したら true、失敗したらエラー通知まで行って false を返す（画面遷移は呼び出し側）。
export function useSignUp() {
  const { notifyError } = useErrorNotification()
  const { mutateAsync } = useSignup()
  const { user } = useAuth()
  const queryClient = useQueryClient()
  const [isSubmitting, setIsSubmitting] = useState(false)

  const submit = async (input: SignUpInput): Promise<boolean> => {
    setIsSubmitting(true)
    try {
      await mutateAsync({
        data: {
          display_name: input.displayName,
          university: input.university,
          faculty: input.faculty,
          grade: input.grade,
        },
      })
      // ガード（useRegistrationStatus）が古い「未登録」を持ち続けないようにする
      if (user) await queryClient.invalidateQueries({ queryKey: getGetUserByIdQueryKey(user.userId) })
      return true
    } catch (err) {
      notifyError(err)
      return false
    } finally {
      setIsSubmitting(false)
    }
  }

  return { submit, isSubmitting }
}
