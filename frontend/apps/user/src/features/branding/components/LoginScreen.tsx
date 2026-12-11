import type { ReactNode } from 'react'
import Box from '@mui/material/Box'
import Paper from '@mui/material/Paper'
import Typography from '@mui/material/Typography'
import type { BrandingConfig } from '../types'
import { BrandMark } from './BrandMark'

type Props = {
  branding: BrandingConfig
  /** ログインボタンなど（呼び出し側が用意する） */
  action: ReactNode
}

const gradient = 'linear-gradient(145deg, var(--c-main) 0%, var(--c-dark) 100%)'

// ログイン画面。branding.loginLayout で 3 パターンから切り替わる。
export function LoginScreen({ branding, action }: Props) {
  const { appName, tagline, logoUrl, loginLayout } = branding

  const footer = (
    <Typography variant="caption" color="text.secondary" sx={{ mt: 3, display: 'block', textAlign: 'center' }}>
      ログインすると、利用規約とプライバシーポリシーに同意したものとみなされます
    </Typography>
  )

  if (loginLayout === 'hero') {
    return (
      <Box
        data-testid="login-screen"
        data-layout="hero"
        sx={(t) => ({
          '--c-main': t.palette.primary.main,
          '--c-dark': t.palette.primary.dark,
          minHeight: '100dvh',
          display: 'flex',
          flexDirection: 'column',
          justifyContent: 'space-between',
          alignItems: 'center',
          px: 3,
          py: 6,
          color: '#fff',
          background: gradient,
        })}
      >
        <Box />
        <Box sx={{ textAlign: 'center' }}>
          <BrandMark appName={appName} logoUrl={logoUrl} size={96} inverted />
          <Typography variant="h4" component="h1" sx={{ mt: 3, fontWeight: 800 }}>
            {appName}
          </Typography>
          <Typography sx={{ mt: 1, opacity: 0.85 }}>{tagline}</Typography>
        </Box>
        <Box sx={{ width: '100%', maxWidth: 360 }}>
          {action}
          <Typography variant="caption" sx={{ mt: 3, display: 'block', textAlign: 'center', opacity: 0.75 }}>
            ログインすると、利用規約とプライバシーポリシーに同意したものとみなされます
          </Typography>
        </Box>
      </Box>
    )
  }

  if (loginLayout === 'split') {
    return (
      <Box
        data-testid="login-screen"
        data-layout="split"
        sx={(t) => ({
          '--c-main': t.palette.primary.main,
          '--c-dark': t.palette.primary.dark,
          minHeight: '100dvh',
          display: 'flex',
          flexDirection: { xs: 'column', md: 'row' },
        })}
      >
        <Box
          sx={{
            flex: { xs: '0 0 auto', md: 1 },
            background: gradient,
            color: '#fff',
            display: 'flex',
            flexDirection: 'column',
            justifyContent: 'center',
            alignItems: { xs: 'flex-start', md: 'center' },
            px: { xs: 3, md: 8 },
            pt: { xs: 6, md: 0 },
            pb: { xs: 9, md: 0 },
          }}
        >
          <BrandMark appName={appName} logoUrl={logoUrl} size={64} inverted />
          <Typography variant="h4" component="h1" sx={{ mt: 2, fontWeight: 800 }}>
            {appName}
          </Typography>
          <Typography sx={{ mt: 1, opacity: 0.85 }}>{tagline}</Typography>
        </Box>
        <Box
          sx={{
            flex: { xs: 1, md: 1 },
            bgcolor: 'background.paper',
            mt: { xs: -4, md: 0 },
            borderTopLeftRadius: { xs: 28, md: 0 },
            borderTopRightRadius: { xs: 28, md: 0 },
            px: 3,
            py: 5,
            display: 'flex',
            flexDirection: 'column',
            justifyContent: 'center',
            alignItems: 'center',
          }}
        >
          <Box sx={{ width: '100%', maxWidth: 360 }}>
            <Typography variant="h6" component="h2" sx={{ fontWeight: 700, mb: 2 }}>
              ログイン
            </Typography>
            {action}
            {footer}
          </Box>
        </Box>
      </Box>
    )
  }

  // centered
  return (
    <Box
      data-testid="login-screen"
      data-layout="centered"
      sx={(t) => ({
        '--c-main': t.palette.primary.main,
        '--c-dark': t.palette.primary.dark,
        minHeight: '100dvh',
        display: 'flex',
        alignItems: 'center',
        justifyContent: 'center',
        px: 2,
        background: `radial-gradient(circle at 20% 0%, ${t.palette.primary.light}33, transparent 55%), ${t.palette.background.default}`,
      })}
    >
      <Paper elevation={0} sx={{ width: '100%', maxWidth: 400, p: 4, border: 1, borderColor: 'divider', boxShadow: '0 12px 40px rgba(15,23,42,0.08)' }}>
        <Box sx={{ textAlign: 'center', mb: 4 }}>
          <Box sx={{ display: 'inline-flex' }}>
            <BrandMark appName={appName} logoUrl={logoUrl} size={64} />
          </Box>
          <Typography variant="h5" component="h1" sx={{ mt: 2, fontWeight: 800 }}>
            {appName}
          </Typography>
          <Typography variant="body2" color="text.secondary" sx={{ mt: 0.5 }}>
            {tagline}
          </Typography>
        </Box>
        {action}
        {footer}
      </Paper>
    </Box>
  )
}
