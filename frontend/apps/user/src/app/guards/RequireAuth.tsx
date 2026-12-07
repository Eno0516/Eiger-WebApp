import { Navigate, Outlet, useLocation } from 'react-router-dom'
import { useAuth } from '@eiger/shared/hooks'

// 認証必須ルート用ガード。
// 未認証の場合は /login にリダイレクトする。
export function RequireAuth() {
  const { isAuthenticated } = useAuth()
  const location = useLocation()

  if (!isAuthenticated) {
    // ログイン後に元のページへ戻れるよう、現在のパスを state に渡す
    return <Navigate to="/login" state={{ from: location }} replace />
  }

  return <Outlet />
}
