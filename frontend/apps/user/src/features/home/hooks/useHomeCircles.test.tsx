import { renderHook } from '@testing-library/react'
import { describe, it, expect, vi, beforeEach } from 'vitest'
import { useHomeCircles } from './useHomeCircles'

const { mockUseListCircles } = vi.hoisted(() => ({ mockUseListCircles: vi.fn() }))

vi.mock('@eiger/gen', () => ({
  useListCircles: () => mockUseListCircles(),
}))

const apiCircle = (id: string, name: string, description = '') => ({
  id,
  name,
  description,
  application_form_url: '',
  spreadsheet_id: '',
  created_at: '2026-01-01T00:00:00Z',
  updated_at: '2026-01-01T00:00:00Z',
})

describe('useHomeCircles', () => {
  beforeEach(() => vi.clearAllMocks())

  describe('正常系', () => {
    it('API のサークルを画面用の形に変換して返す', () => {
      mockUseListCircles.mockReturnValue({ data: [apiCircle('c1', 'テニス部', '毎週水曜')], isLoading: false })
      const { result } = renderHook(() => useHomeCircles())
      expect(result.current.circles).toEqual([{ id: 'c1', name: 'テニス部', description: '毎週水曜' }])
    })

    it('サークルは名前順に並ぶ', () => {
      mockUseListCircles.mockReturnValue({
        data: [apiCircle('c2', 'ろ'), apiCircle('c1', 'あ')],
        isLoading: false,
      })
      const { result } = renderHook(() => useHomeCircles())
      expect(result.current.circles.map((c) => c.id)).toEqual(['c1', 'c2'])
    })

    it('読み込み中は isLoading が true で、サークルは空', () => {
      mockUseListCircles.mockReturnValue({ data: undefined, isLoading: true })
      const { result } = renderHook(() => useHomeCircles())
      expect(result.current.isLoading).toBe(true)
      expect(result.current.circles).toEqual([])
    })
  })
})
