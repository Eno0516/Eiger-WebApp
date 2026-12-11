import Avatar from '@mui/material/Avatar'

type Props = {
  appName: string
  logoUrl: string | null
  size?: number
  /** 背景が濃い色の上に置くとき true（白抜きにする） */
  inverted?: boolean
}

// ロゴ画像。未設定なら頭文字を丸いアイコンで表示する。
export function BrandMark({ appName, logoUrl, size = 40, inverted = false }: Props) {
  return (
    <Avatar
      src={logoUrl ?? undefined}
      alt={appName}
      variant="rounded"
      sx={{
        width: size,
        height: size,
        fontWeight: 800,
        fontSize: size * 0.5,
        bgcolor: inverted ? 'rgba(255,255,255,0.2)' : 'primary.main',
        color: '#fff',
        borderRadius: `${size * 0.28}px`,
      }}
    >
      {appName.slice(0, 1).toUpperCase()}
    </Avatar>
  )
}
