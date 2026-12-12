import { useState } from 'react'
import liff from '@line/liff'
import { useApplyCircle } from '@eiger/gen'
import { useErrorNotification } from '@eiger/shared/errors'

export type CircleApplyInput = {
  /** 本名（GAS → Circle Sheet にのみ送る） */
  realName: string
  /** 学籍番号（GAS → Circle Sheet にのみ送る） */
  studentId: string
}

type GasResponse = { status: 'ok' } | { status: 'error'; message?: string }

// サークル申請: 本名・学籍番号を GAS（Circle Sheet）へ書いてから、バックエンドへ申請する。
// 順序を守る理由: シートに書けていないのに申請だけが残ることを防ぐため。
// circle_key にはサークル ID を使う（GAS 側の対応表でシートを引く）。
// 成功したら true、失敗したらエラー通知まで行って false を返す（画面遷移は呼び出し側）。
export function useApplyToCircle(circleId: string) {
  const { notifyError } = useErrorNotification()
  const { mutateAsync } = useApplyCircle()
  const [isSubmitting, setIsSubmitting] = useState(false)

  const writeToCircleSheet = async (input: CircleApplyInput) => {
    const gasUrl = import.meta.env.VITE_GAS_CIRCLE_SHEET_URL as string | undefined
    if (!gasUrl) throw new Error('登録先の設定がありません。管理者にお問い合わせください。')

    await liff.init({ liffId: import.meta.env.VITE_LIFF_ID as string })
    const idToken = liff.getIDToken()
    if (!idToken) throw new Error('ログインの有効期限が切れました。もう一度ログインしてください。')

    // GAS は CORS のプリフライトに応答できないため、text/plain の「単純リクエスト」で送る
    const res = await fetch(gasUrl, {
      method: 'POST',
      headers: { 'Content-Type': 'text/plain;charset=utf-8' },
      body: JSON.stringify({
        id_token: idToken,
        circle_key: circleId,
        real_name: input.realName,
        student_id: input.studentId,
      }),
    })
    const body = (await res.json()) as GasResponse
    if (body.status !== 'ok') {
      throw new Error('申請に失敗しました。時間をおいてもう一度お試しください。')
    }
  }

  const submit = async (input: CircleApplyInput): Promise<boolean> => {
    setIsSubmitting(true)
    try {
      await writeToCircleSheet(input)
      await mutateAsync({ id: circleId })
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
