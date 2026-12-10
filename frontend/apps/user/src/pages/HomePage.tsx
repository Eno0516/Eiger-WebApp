import { useNavigate } from 'react-router-dom'
import { HomeScreen, useBranding } from '../features/branding'
import { useHomeCircles } from '../features/home'

// ホームページ（認証済みユーザー向け）
export function HomePage() {
  const navigate = useNavigate()
  const branding = useBranding()
  const { circles, isLoading } = useHomeCircles()

  return (
    <HomeScreen
      appName={branding.appName}
      tagline={branding.tagline}
      layout={branding.homeLayout}
      circles={circles}
      isLoading={isLoading}
      onSelectCircle={(id) => navigate(`/club_page/${id}`)}
    />
  )
}
