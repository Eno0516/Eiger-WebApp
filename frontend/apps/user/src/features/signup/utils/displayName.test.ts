import { describe, it, expect } from 'vitest'
import { isValidDisplayName } from './displayName'

describe('isValidDisplayName', () => {
  describe('正常系', () => {
    it.each(['た', 'たろう', 'ろくもじです'])('ひらがな 1〜6 文字（%s）は有効', (name) => {
      expect(isValidDisplayName(name)).toBe(true)
    })

    it('長音（ー）は使える', () => {
      expect(isValidDisplayName('たろー')).toBe(true)
    })
  })

  describe('異常系', () => {
    it.each(['', ' ', '　'])('空・空白だけ（%j）は無効', (name) => {
      expect(isValidDisplayName(name)).toBe(false)
    })

    it('7 文字以上は無効', () => {
      expect(isValidDisplayName('ななもじもじもじ')).toBe(false)
    })

    it.each(['山田', 'タロウ', 'taro', 'たろ1', 'たろ・', 'た ろ'])('ひらがな以外（%s）は無効', (name) => {
      expect(isValidDisplayName(name)).toBe(false)
    })
  })
})
