import { describe, it, expect } from 'vitest'
import { resolveRedirectUrl } from './resolveRedirectUrl'

describe('resolveRedirectUrl', () => {
  describe('正常系', () => {
    it('redirect_url=/foo のとき /foo を返す', () => {
      // Arrange
      const params = new URLSearchParams('redirect_url=/foo')

      // Act
      const got = resolveRedirectUrl(params)

      // Assert
      expect(got).toBe('/foo')
    })

    it('クエリ付きのパスはそのまま返す', () => {
      // Arrange
      const params = new URLSearchParams('redirect_url=' + encodeURIComponent('/circles/1/events?tab=info'))

      // Act
      const got = resolveRedirectUrl(params)

      // Assert
      expect(got).toBe('/circles/1/events?tab=info')
    })

    it('redirect_url がないとき / を返す', () => {
      // Arrange
      const params = new URLSearchParams('')

      // Act
      const got = resolveRedirectUrl(params)

      // Assert
      expect(got).toBe('/')
    })
  })

  describe('異常系', () => {
    it.each([
      ['外部 URL', 'https://evil.example.com'],
      ['プロトコル相対 URL', '//evil.example.com'],
      ['バックスラッシュを使った外部 URL', '/\\evil.example.com'],
      ['javascript スキーム', 'javascript:alert(1)'],
      ['空文字', ''],
    ])('%s のとき / を返す', (_, redirectUrl) => {
      // Arrange
      const params = new URLSearchParams()
      params.set('redirect_url', redirectUrl)

      // Act
      const got = resolveRedirectUrl(params)

      // Assert
      expect(got).toBe('/')
    })
  })
})
