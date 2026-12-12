import { Outlet } from 'react-router-dom'
import Box from '@mui/material/Box'
import Typography from '@mui/material/Typography'
import { BrandMark, useBranding } from '../../features/branding'

export function UserLayout() {
  const { appName, logoUrl } = useBranding()
  return (
    <Box sx={{ maxWidth: 480, mx: 'auto', minHeight: '100dvh', display: 'flex', flexDirection: 'column' }}>
      <Box
        component="header"
        sx={{
          position: 'sticky',
          top: 0,
          zIndex: 10,
          display: 'flex',
          alignItems: 'center',
          gap: 1.5,
          px: 2,
          py: 1.25,
          bgcolor: 'rgba(255,255,255,0.9)',
          backdropFilter: 'blur(8px)',
          borderBottom: 1,
          borderColor: 'divider',
        }}
      >
        <BrandMark appName={appName} logoUrl={logoUrl} size={32} />
        <Typography component="h1" sx={{ fontSize: '1.0625rem', fontWeight: 800 }}>
          {appName}
        </Typography>
      </Box>
      <Box component="main" sx={{ flex: 1, p: 2 }}>
        <Outlet />
      </Box>
    </Box>
  )
}
