import Box from '@mui/material/Box'
import Button from '@mui/material/Button'
import Chip from '@mui/material/Chip'
import Typography from '@mui/material/Typography'
import type { LauncherApp } from '../types'

type Props = {
  circleName: string
  apps: LauncherApp[]
  onBack: () => void
  onOpenApp: (appId: string) => void
}

// サークルのトップ画面。ミニアプリをアイコンで並べるランチャー。
export function CircleLauncher({ circleName, apps, onBack, onOpenApp }: Props) {
  return (
    <Box data-testid="circle-page">
      <Button size="small" onClick={onBack} data-testid="circle-back" sx={{ mb: 1, ml: -1 }}>
        ‹ ホームに戻る
      </Button>

      <Box
        sx={{
          mb: 3,
          p: 3,
          borderRadius: 4,
          color: 'primary.contrastText',
          background: (t) => `linear-gradient(135deg, ${t.palette.primary.main}, ${t.palette.primary.dark})`,
        }}
      >
        <Typography variant="overline" sx={{ opacity: 0.8 }}>
          サークル
        </Typography>
        <Typography variant="h5" component="h2" sx={{ fontWeight: 800, wordBreak: 'break-word' }}>
          {circleName}
        </Typography>
      </Box>

      <Typography variant="subtitle2" component="h3" color="text.secondary" sx={{ mb: 1.5, fontWeight: 700 }}>
        ミニアプリ
      </Typography>

      <Box component="section" aria-label="ミニアプリ一覧" sx={{ display: 'grid', gridTemplateColumns: 'repeat(2, 1fr)', gap: 1.5 }}>
        {apps.map((app) => (
          <Box
            key={app.id}
            component="button"
            type="button"
            data-testid={`launcher-app-${app.id}`}
            disabled={!app.available}
            onClick={() => onOpenApp(app.id)}
            sx={{
              all: 'unset',
              boxSizing: 'border-box',
              cursor: app.available ? 'pointer' : 'default',
              opacity: app.available ? 1 : 0.7,
              display: 'flex',
              flexDirection: 'column',
              gap: 1,
              p: 2,
              borderRadius: 3,
              bgcolor: 'background.paper',
              border: 1,
              borderColor: 'divider',
              '&:focus-visible': { outline: 2, outlineStyle: 'solid', outlineColor: 'primary.main' },
            }}
          >
            <Box
              aria-hidden
              sx={{
                width: 44,
                height: 44,
                borderRadius: '14px',
                display: 'grid',
                placeItems: 'center',
                bgcolor: 'primary.main',
                color: 'primary.contrastText',
                fontWeight: 800,
                fontSize: 20,
              }}
            >
              {app.name.slice(0, 1)}
            </Box>
            <Typography sx={{ fontWeight: 700 }}>{app.name}</Typography>
            <Typography variant="caption" color="text.secondary">
              {app.description}
            </Typography>
            {!app.available && <Chip size="small" label="準備中" sx={{ alignSelf: 'flex-start' }} />}
          </Box>
        ))}
      </Box>
    </Box>
  )
}
