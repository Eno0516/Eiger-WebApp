import { useNavigate } from 'react-router-dom'
import { HomeScreen, useBranding } from '../features/branding'
import { useCircleMemberships, useHomeCircles } from '../features/home'

// ホームページ（認証済みユーザー向け）。
// サークルへの参加申請ができ、参加済みのサークルには入れる。
export function HomePage() {
  const navigate = useNavigate()
  const branding = useBranding()
  const { circles, isLoading: isCirclesLoading } = useHomeCircles()
  const { statusOf, isApplying, isLoading: isMembershipsLoading } = useCircleMemberships()

  return (
    <HomeScreen
      appName={branding.appName}
      tagline={branding.tagline}
      layout={branding.homeLayout}
      circles={circles.map((c) => ({ ...c, status: statusOf(c.id) }))}
      isLoading={isCirclesLoading || isMembershipsLoading}
      isApplying={isApplying}
      onSelectCircle={(id) => navigate(`/club_page/${id}`)}
      // 申請は専用ページを通す（本名・学籍番号をサークルのシートへ書くため。未登録ならそこで登録へ促す）
      onApplyCircle={(id) => navigate(`/circles/${id}/apply`)}
    />
  )
}
