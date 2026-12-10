import Box from '@mui/material/Box'
import ButtonBase from '@mui/material/ButtonBase'
import Skeleton from '@mui/material/Skeleton'
import Typography from '@mui/material/Typography'
import type { SxProps, Theme } from '@mui/material/styles'
import type { HomeLayout } from '../types'

export type HomeCircleItem = { id: string; name: string; description: string }

type Props = {
  appName: string
  tagline: string
  layout: HomeLayout
  circles: HomeCircleItem[]
  isLoading: boolean
  onSelectCircle: (circleId: string) => void
}

function CircleBadge({ name, size }: { name: string; size: number }) {
  return (
    <Box
      aria-hidden
      sx={{
        width: size,
        height: size,
        flexShrink: 0,
        borderRadius: `${size * 0.3}px`,
        bgcolor: 'primary.main',
        color: 'primary.contrastText',
        display: 'grid',
        placeItems: 'center',
        fontWeight: 800,
        fontSize: size * 0.45,
      }}
    >
      {name.slice(0, 1)}
    </Box>
  )
}

function CircleItem({ circle, layout, onSelect }: { circle: HomeCircleItem; layout: HomeLayout; onSelect: () => void }) {
  const base = {
    textAlign: 'left',
    bgcolor: 'background.paper',
    border: 1,
    borderColor: 'divider',
    borderRadius: 3,
    '&:hover': { borderColor: 'primary.main' },
  } as const

  if (layout === 'compact') {
    return (
      <ButtonBase
        data-testid={`circle-item-${circle.id}`}
        onClick={onSelect}
        sx={{ ...base, flexDirection: 'column', gap: 1, p: 2, justifyContent: 'flex-start', alignItems: 'center' }}
      >
        <CircleBadge name={circle.name} size={48} />
        <Typography variant="body2" sx={{ fontWeight: 700, textAlign: 'center', wordBreak: 'break-word' }}>
          {circle.name}
        </Typography>
      </ButtonBase>
    )
  }

  if (layout === 'list') {
    return (
      <ButtonBase
        data-testid={`circle-item-${circle.id}`}
        onClick={onSelect}
        sx={{ ...base, display: 'flex', gap: 2, p: 1.5, width: '100%', justifyContent: 'flex-start' }}
      >
        <CircleBadge name={circle.name} size={44} />
        <Box sx={{ minWidth: 0, flex: 1 }}>
          <Typography sx={{ fontWeight: 700 }} noWrap>
            {circle.name}
          </Typography>
          {circle.description && (
            <Typography variant="body2" color="text.secondary" noWrap>
              {circle.description}
            </Typography>
          )}
        </Box>
        <Typography aria-hidden color="text.disabled">›</Typography>
      </ButtonBase>
    )
  }

  // cards
  return (
    <ButtonBase
      data-testid={`circle-item-${circle.id}`}
      onClick={onSelect}
      sx={{ ...base, display: 'flex', flexDirection: 'column', alignItems: 'stretch', gap: 1.5, p: 2.5, width: '100%', boxShadow: '0 4px 16px rgba(15,23,42,0.05)' }}
    >
      <Box sx={{ display: 'flex', alignItems: 'center', gap: 1.5 }}>
        <CircleBadge name={circle.name} size={44} />
        <Typography variant="subtitle1" sx={{ fontWeight: 800, wordBreak: 'break-word' }}>
          {circle.name}
        </Typography>
      </Box>
      {circle.description && (
        <Typography variant="body2" color="text.secondary" sx={{ display: '-webkit-box', WebkitLineClamp: 3, WebkitBoxOrient: 'vertical', overflow: 'hidden' }}>
          {circle.description}
        </Typography>
      )}
    </ButtonBase>
  )
}

// ホーム画面。layout で「カード / リスト / コンパクト」を切り替える。
export function HomeScreen({ appName, tagline, layout, circles, isLoading, onSelectCircle }: Props) {
  const gridSx: SxProps<Theme> =
    layout === 'compact'
      ? { display: 'grid', gridTemplateColumns: 'repeat(3, 1fr)', gap: 1.5 }
      : { display: 'flex', flexDirection: 'column', gap: 1.5 }

  return (
    <Box data-testid="home-page" data-layout={layout}>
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
          ようこそ
        </Typography>
        <Typography variant="h5" component="h2" sx={{ fontWeight: 800 }}>
          {appName}
        </Typography>
        {tagline && <Typography variant="body2" sx={{ mt: 0.5, opacity: 0.9 }}>{tagline}</Typography>}
      </Box>

      <Typography variant="subtitle2" component="h3" color="text.secondary" sx={{ mb: 1.5, fontWeight: 700 }}>
        サークル
      </Typography>

      <section aria-label="サークル一覧">
        {isLoading ? (
          <Box sx={gridSx} role="status" aria-label="読み込み中">
            {[0, 1, 2].map((i) => (
              <Skeleton key={i} variant="rounded" height={layout === 'compact' ? 96 : 72} />
            ))}
          </Box>
        ) : circles.length === 0 ? (
          <Typography color="text.secondary" sx={{ py: 4, textAlign: 'center' }}>
            まだ参加できるサークルがありません
          </Typography>
        ) : (
          <Box sx={gridSx}>
            {circles.map((c) => (
              <CircleItem key={c.id} circle={c} layout={layout} onSelect={() => onSelectCircle(c.id)} />
            ))}
          </Box>
        )}
      </section>
    </Box>
  )
}
