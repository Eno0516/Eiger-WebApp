import { BrowserRouter, Routes, Route } from 'react-router-dom'
import { UserLayout } from '@app/layouts/UserLayout'
import { RequireAuth } from '@app/guards/RequireAuth'
import { RequireRegistered } from '@app/guards/RequireRegistered'
import { LoginPage } from '@pages/LoginPage'
import { HomePage } from '@pages/HomePage'
import { SignUpPage } from '@pages/SignUpPage'
import { EventPage } from '@pages/EventPage'
import { EventDetailPage } from '@pages/EventDetailPage'
import { EventManagePage } from '@pages/EventManagePage'
import { CircleApplyPage } from '@pages/CircleApplyPage'
import { CirclePage } from '@pages/CirclePage'
import { MiniAppPage } from '@pages/MiniAppPage'

export function AppRouter() {
  return (
    <BrowserRouter>
      <Routes>
        {/* 認証不要 */}
        <Route path="/login" element={<LoginPage />} />

        {/* 認証必須 */}
        <Route element={<RequireAuth />}>
          <Route element={<UserLayout />}>
            {/* 初期登録（未登録・必須項目の欠落でも入れる） */}
            <Route path="/sign_up" element={<SignUpPage />} />

            {/* 初期登録の完了が必要 */}
            <Route element={<RequireRegistered />}>
              <Route path="/" element={<HomePage />} />
              <Route path="/user_home/:appUUID" element={<div>ユーザーホーム（未実装）</div>} />
              <Route path="/club_page/:circleUUID" element={<CirclePage />} />
              <Route path="/club_page/:circleUUID/apps/:appId" element={<MiniAppPage />} />
              <Route path="/circles/:circleId/events/:eventId" element={<EventPage />} />
              <Route path="/events/:eventId" element={<EventDetailPage />} />
              <Route path="/events/:eventId/manage" element={<EventManagePage />} />
              <Route path="/circles/:circleId/apply" element={<CircleApplyPage />} />
            </Route>
          </Route>
        </Route>
      </Routes>
    </BrowserRouter>
  )
}
