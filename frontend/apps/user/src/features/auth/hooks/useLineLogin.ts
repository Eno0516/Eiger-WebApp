import { useState } from 'react'
import liff from '@line/liff'
import { lineAuth } from '@eiger/gen'
import { useAuth } from '@eiger/shared/hooks'

const LIFF_ID = import.meta.env.VITE_LIFF_ID as string
const LOGIN_ERROR_MESSAGE = 'LINE ログインに失敗しました。もう一度お試しください。'

// 開発用: make dev のときだけ LINE 認証をモックにして、LINE なしで画面を確認できるようにする。
// import.meta.env.DEV を併せて見るため、本番ビルドではモックにならない。
const isDevLineMock = () => import.meta.env.DEV && import.meta.env.VITE_DEV_LINE_MOCK === 'true'
const DEV_MOCK_ID_TOKEN = 'dev:user'

export type LineLoginResult = {
  /** 初回ログイン（未登録ユーザー）かどうか */
  isNewUser: boolean
}

// LINE ログイン（LIFF 初期化 → ID トークン取得 → サーバー認証 → トークン保存）をまとめたフック。
// 画面遷移は呼び出し側で行う。
export function useLineLogin() {
  const { login } = useAuth()
  const [error, setError] = useState<string | null>(null)

  /**
   * ログインを実行する。
   * 成功時は結果を返し、LINE のログイン画面へ遷移した場合や失敗時は null を返す。
   */
  const loginWithLine = async (): Promise<LineLoginResult | null> => {
    try {
      if (isDevLineMock()) {
        const data = await lineAuth({ id_token: DEV_MOCK_ID_TOKEN })
        login(data.token)
        return { isNewUser: data.is_new_user }
      }

      await liff.init({ liffId: LIFF_ID })

      if (!liff.isLoggedIn()) {
        liff.login()
        return null
      }

      // LIFF は ID トークンを覚えていて、期限（約 1 時間）が切れていても返してしまう。
      // 期限切れを送るとサーバーが 401 を返すため、その場合は LINE にログインし直して新しいトークンを得る。
      const expiresAt = liff.getDecodedIDToken()?.exp
      if (expiresAt !== undefined && expiresAt * 1000 <= Date.now()) {
        liff.logout()
        liff.login()
        return null
      }

      const idToken = liff.getIDToken()
      if (!idToken) {
        setError(LOGIN_ERROR_MESSAGE)
        return null
      }

      const data = await lineAuth({ id_token: idToken })
      login(data.token)
      return { isNewUser: data.is_new_user }
    } catch {
      setError(LOGIN_ERROR_MESSAGE)
      return null
    }
  }

  return { loginWithLine, error }
}
