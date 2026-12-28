import { useMemo } from 'react'
import { Navigate, useNavigate, useParams } from 'react-router-dom'
import Box from '@mui/material/Box'
import Button from '@mui/material/Button'
import { findMiniapp } from '@app/miniapps/registry'

import { useCircleMemberships } from '../features/home'
import { createMiniappClient } from '../features/miniapp'

// ミニアプリを表示するページ（/club_page/:circleUUID/apps/:appId）。参加済みのメンバーだけが入れる。
export function MiniAppPage() {
  const { circleUUID = '', appId = '' } = useParams()
  const navigate = useNavigate()
  const { statusOf, isAdminOf, isLoading } = useCircleMemberships()
  const miniapp = findMiniapp(appId)
  const client = useMemo(() => createMiniappClient(appId), [appId])

  if (isLoading) return <div role="status">Loading...</div>
  if (statusOf(circleUUID) !== 'member') return <Navigate to="/" replace />
  if (!miniapp) return <Navigate to={`/club_page/${circleUUID}`} replace />

  return (
    <Box data-testid="miniapp-page">
      <Button size="small" onClick={() => navigate(`/club_page/${circleUUID}`)} sx={{ mb: 1, ml: -1 }}>
        ‹ サークルに戻る
      </Button>
      <miniapp.Panel circleId={circleUUID} client={client} isAdmin={isAdminOf(circleUUID)} />
    </Box>
  )
}
