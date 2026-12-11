import { Navigate, useNavigate, useParams } from 'react-router-dom'
import { CircleLauncher, PLACEHOLDER_APPS } from '../features/circle'
import { useCircleMemberships, useHomeCircles } from '../features/home'

// サークルのトップ画面（ミニアプリのランチャー）。参加済みのメンバーだけが入れる。
export function CirclePage() {
  const { circleUUID = '' } = useParams()
  const navigate = useNavigate()
  const { circles, isLoading } = useHomeCircles()
  const { statusOf } = useCircleMemberships()

  if (isLoading) return <div role="status">Loading...</div>

  const circle = circles.find((c) => c.id === circleUUID)
  if (!circle || statusOf(circleUUID) !== 'member') return <Navigate to="/" replace />

  return (
    <CircleLauncher
      circleName={circle.name}
      apps={PLACEHOLDER_APPS}
      onBack={() => navigate('/')}
      // TODO: ミニアプリの画面ができたらここで遷移する
      onOpenApp={() => undefined}
    />
  )
}
