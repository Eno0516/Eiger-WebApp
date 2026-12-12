import { Navigate, Outlet, useLocation } from 'react-router-dom'
import { useRegistrationStatus } from '@features/signup'

// 初期登録の完了が必要なルート用ガード（RequireAuth の内側に置く）。
// 未登録、または必須項目が欠けているユーザーは /sign_up へ飛ばす。
// 入力が終わったら、元のページ（redirect_url）へ戻る。
export function RequireRegistered() {
  const status = useRegistrationStatus()
  const location = useLocation()

  if (status === 'loading') return null

  if (status === 'unregistered') {
    const from = `${location.pathname}${location.search}`
    return <Navigate to={{ pathname: '/sign_up', search: `?redirect_url=${encodeURIComponent(from)}` }} replace />
  }

  return <Outlet />
}
