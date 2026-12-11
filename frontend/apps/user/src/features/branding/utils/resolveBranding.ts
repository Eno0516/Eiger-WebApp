import { HOME_LAYOUTS, LOGIN_LAYOUTS, type BrandingConfig } from '../types'
import { DEFAULT_BRANDING } from './defaultBranding'

const HEX_COLOR = /^#[0-9a-fA-F]{6}$/

function pickString(value: unknown, fallback: string): string {
  return typeof value === 'string' && value.trim() !== '' ? value.trim() : fallback
}

function pickOneOf<T extends string>(value: unknown, allowed: readonly T[], fallback: T): T {
  return allowed.find((a) => a === value) ?? fallback
}

// 画像として読み込んでよいのは http(s) と相対パスだけ
function pickImageUrl(value: unknown): string | null {
  if (typeof value !== 'string') return null
  const url = value.trim()
  if (url === '') return null
  if (/^https?:\/\//i.test(url) || (url.startsWith('/') && !url.startsWith('//'))) return url
  return null
}

// 外から来た設定（API・保存値）を、画面が安全に使えるブランド設定に整える。
export function resolveBranding(input: unknown): BrandingConfig {
  if (typeof input !== 'object' || input === null) return DEFAULT_BRANDING
  const raw = input as Record<string, unknown>
  return {
    appName: pickString(raw.appName, DEFAULT_BRANDING.appName),
    tagline: typeof raw.tagline === 'string' ? raw.tagline.trim() : DEFAULT_BRANDING.tagline,
    logoUrl: pickImageUrl(raw.logoUrl),
    faviconUrl: pickImageUrl(raw.faviconUrl),
    primaryColor:
      typeof raw.primaryColor === 'string' && HEX_COLOR.test(raw.primaryColor)
        ? raw.primaryColor
        : DEFAULT_BRANDING.primaryColor,
    loginLayout: pickOneOf(raw.loginLayout, LOGIN_LAYOUTS, DEFAULT_BRANDING.loginLayout),
    homeLayout: pickOneOf(raw.homeLayout, HOME_LAYOUTS, DEFAULT_BRANDING.homeLayout),
  }
}
