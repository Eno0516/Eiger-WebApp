import { describe, it, expect } from 'vitest'
import { resolveBranding } from './resolveBranding'
import { DEFAULT_BRANDING } from './defaultBranding'

describe('resolveBranding', () => {
  describe('正常系', () => {
    it('何も設定されていなければ既定のブランド設定になる', () => {
      expect(resolveBranding(undefined)).toEqual(DEFAULT_BRANDING)
      expect(resolveBranding(null)).toEqual(DEFAULT_BRANDING)
    })

    it('設定された項目だけが既定値を上書きする', () => {
      const result = resolveBranding({ appName: 'Rikka Club', loginLayout: 'hero' })
      expect(result.appName).toBe('Rikka Club')
      expect(result.loginLayout).toBe('hero')
      expect(result.homeLayout).toBe(DEFAULT_BRANDING.homeLayout)
    })

    it('ロゴとファビコンの URL を受け取れる', () => {
      const result = resolveBranding({ logoUrl: 'https://example.com/a.png', faviconUrl: '/f.ico' })
      expect(result.logoUrl).toBe('https://example.com/a.png')
      expect(result.faviconUrl).toBe('/f.ico')
    })
  })

  describe('異常系', () => {
    it('存在しないレイアウト名は既定のレイアウトに戻す', () => {
      const result = resolveBranding({ loginLayout: 'nope', homeLayout: 'xxx' })
      expect(result.loginLayout).toBe(DEFAULT_BRANDING.loginLayout)
      expect(result.homeLayout).toBe(DEFAULT_BRANDING.homeLayout)
    })

    it('#RRGGBB でない色は既定の色に戻す', () => {
      expect(resolveBranding({ primaryColor: 'red' }).primaryColor).toBe(DEFAULT_BRANDING.primaryColor)
      expect(resolveBranding({ primaryColor: '#12345' }).primaryColor).toBe(DEFAULT_BRANDING.primaryColor)
    })

    it('空文字のアプリ名は既定のアプリ名に戻す', () => {
      expect(resolveBranding({ appName: '   ' }).appName).toBe(DEFAULT_BRANDING.appName)
    })

    it('javascript: など http(s)・相対パス以外の画像 URL は無視する', () => {
      expect(resolveBranding({ logoUrl: 'javascript:alert(1)' }).logoUrl).toBeNull()
      expect(resolveBranding({ faviconUrl: 'data:text/html,x' }).faviconUrl).toBeNull()
    })

    it('オブジェクトでない入力は既定のブランド設定になる', () => {
      expect(resolveBranding('oops')).toEqual(DEFAULT_BRANDING)
    })
  })
})
