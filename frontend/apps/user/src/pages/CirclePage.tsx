import { Navigate, useNavigate, useParams } from 'react-router-dom'
import { launcherApps } from '@app/miniapps/registry'
import { CircleLauncher } from '../features/circle'
import { useCircleMemberships, useHomeCircles } from '../features/home'

// サークルのトップ画面（ミニアプリのランチャー）。参加済みのメンバーだけが入れる。
export function CirclePage() {
  const { circleUUID = '' } = useParams()
  const navigate = useNavigate()
  const { circles, isLoading: isCirclesLoading } = useHomeCircles()
  const { statusOf, isLoading: isMembershipsLoading } = useCircleMemberships()

  if (isCirclesLoading || isMembershipsLoading) return <div role="status">Loading...</div>

  const circle = circles.find((c) => c.id === circleUUID)
  if (!circle || statusOf(circleUUID) !== 'member') return <Navigate to="/" replace />

  return (
    <CircleLauncher
      circleName={circle.name}
      apps={launcherApps()}
      onBack={() => navigate('/')}
      onOpenApp={(appId) => navigate(`/club_page/${circleUUID}/apps/${appId}`)}
    />
  )
}
