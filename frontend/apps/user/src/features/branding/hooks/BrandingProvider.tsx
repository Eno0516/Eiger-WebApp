import { createContext, useContext, useEffect, useMemo, type ReactNode } from 'react'
import { ThemeProvider } from '@mui/material/styles'
import type { BrandingConfig } from '../types'
import { resolveBranding } from '../utils/resolveBranding'
import { createBrandTheme } from '../utils/createBrandTheme'

const STORAGE_KEY = 'circlehub.branding'
const DEFAULT_FAVICON = '/favicon.svg'

// ブランド設定の取得元。
// TODO: 管理画面から保存する API ができたら、ここだけをその取得に差し替える。
//       それまでは localStorage の 'circlehub.branding'（JSON）で見た目を試せる。
function loadBranding(): BrandingConfig {
  try {
    const stored = window.localStorage.getItem(STORAGE_KEY)
    return resolveBranding(stored ? JSON.parse(stored) : null)
  } catch {
    return resolveBranding(null)
  }
}

const BrandingContext = createContext<BrandingConfig | null>(null)

// 現在のブランド設定を返す。
// eslint-disable-next-line react-refresh/only-export-components
export function useBranding(): BrandingConfig {
  const value = useContext(BrandingContext)
  if (!value) throw new Error('useBranding は BrandingProvider の内側で使う')
  return value
}

// ブランド設定をアプリ全体に配り、テーマ・タブのタイトル・ファビコンへ反映する。
export function BrandingProvider({ children, config }: { children: ReactNode; config?: BrandingConfig }) {
  const branding = useMemo(() => config ?? loadBranding(), [config])
  const theme = useMemo(() => createBrandTheme(branding.primaryColor), [branding.primaryColor])

  useEffect(() => {
    document.title = branding.appName
    let link = document.querySelector<HTMLLinkElement>('link[rel="icon"]')
    if (!link) {
      link = document.createElement('link')
      link.rel = 'icon'
      document.head.appendChild(link)
    }
    link.removeAttribute('type')
    link.href = branding.faviconUrl ?? DEFAULT_FAVICON
  }, [branding.appName, branding.faviconUrl])

  return (
    <BrandingContext.Provider value={branding}>
      <ThemeProvider theme={theme}>{children}</ThemeProvider>
    </BrandingContext.Provider>
  )
}
