import { describe, it, expect } from 'vitest'
import { friendAddUrl } from './friendAddUrl'

describe('friendAddUrl', () => {
  describe('正常系', () => {
    it('https の URL はそのまま返す', () => {
      expect(friendAddUrl('https://line.me/R/ti/p/@xxxx')).toBe('https://line.me/R/ti/p/@xxxx')
    })
  })

  describe('異常系', () => {
    it('未設定ならリンクを出さない（undefined）', () => {
      expect(friendAddUrl(undefined)).toBeUndefined()
    })

    it('空文字・空白だけならリンクを出さない', () => {
      expect(friendAddUrl('')).toBeUndefined()
      expect(friendAddUrl('   ')).toBeUndefined()
    })

    it('http(s) 以外のスキームはリンクにしない', () => {
      expect(friendAddUrl('javascript:alert(1)')).toBeUndefined()
    })
  })
})
