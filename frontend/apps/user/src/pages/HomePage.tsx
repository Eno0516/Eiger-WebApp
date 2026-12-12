import { useNavigate } from 'react-router-dom'
import { HomeScreen, useBranding } from '../features/branding'
import { useCircleMemberships, useHomeCircles } from '../features/home'
import { useEnsureRegistered } from '../features/signup'

// ホームページ（認証済みユーザー向け）。
// サークルへの参加申請ができ、参加済みのサークルには入れる。
export function HomePage() {
  const navigate = useNavigate()
  const branding = useBranding()
  const { circles, isLoading: isCirclesLoading } = useHomeCircles()
  const ensureRegistered = useEnsureRegistered()
  const { statusOf, apply, isApplying, isLoading: isMembershipsLoading } = useCircleMemberships()

  return (
    <HomeScreen
      appName={branding.appName}
      tagline={branding.tagline}
      layout={branding.homeLayout}
      circles={circles.map((c) => ({ ...c, status: statusOf(c.id) }))}
      isLoading={isCirclesLoading || isMembershipsLoading}
      isApplying={isApplying}
      onSelectCircle={(id) => navigate(`/club_page/${id}`)}
      onApplyCircle={async (id) => {
        // 申請の前に初期登録を済ませてもらう。終わったらホームに戻す
        if (await ensureRegistered()) apply(id)
        else navigate(`/sign_up?redirect_url=${encodeURIComponent('/')}`)
      }}
    />
  )
}
