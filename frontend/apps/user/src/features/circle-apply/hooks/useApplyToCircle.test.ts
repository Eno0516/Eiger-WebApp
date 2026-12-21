import { renderHook, act } from '@testing-library/react'
import { describe, it, expect, vi, beforeEach } from 'vitest'
import { useApplyToCircle } from './useApplyToCircle'

const { mockMutateAsync, mockNotifyError, mockGetIDToken, mockInit, mockFetch, mockGetFriendship } = vi.hoisted(() => ({
  mockMutateAsync: vi.fn(),
  mockNotifyError: vi.fn(),
  mockGetIDToken: vi.fn(),
  mockInit: vi.fn(),
  mockFetch: vi.fn(),
  mockGetFriendship: vi.fn(),
}))

vi.mock('@line/liff', () => ({ default: { init: mockInit, getIDToken: mockGetIDToken, getFriendship: mockGetFriendship } }))
vi.mock('@eiger/gen', () => ({ useApplyCircle: () => ({ mutateAsync: mockMutateAsync }) }))
vi.mock('@eiger/shared/errors', async (importOriginal) => {
  const actual = await importOriginal<typeof import('@eiger/shared/errors')>()
  return { ...actual, useErrorNotification: () => ({ notifyError: mockNotifyError }) }
})

const input = { realName: '山田太郎', studentId: '2023001' }
const gasOk = () => ({ json: async () => ({ status: 'ok' }) })
const gasError = () => ({ json: async () => ({ status: 'error', message: 'x' }) })

describe('useApplyToCircle', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    vi.stubGlobal('fetch', mockFetch)
    vi.stubEnv('VITE_GAS_CIRCLE_SHEET_URL', 'https://gas.example/exec')
    mockInit.mockResolvedValue(undefined)
    mockGetIDToken.mockReturnValue('id-token')
    mockGetFriendship.mockResolvedValue({ friendFlag: true })
    mockFetch.mockResolvedValue(gasOk())
    mockMutateAsync.mockResolvedValue(undefined)
  })

  describe('開発用の LINE 認証モック', () => {
    it('モック有効なら、友だち確認も GAS への書き込みもせず、バックエンドへ申請する', async () => {
      vi.stubEnv('VITE_DEV_LINE_MOCK', 'true')
      const { result } = renderHook(() => useApplyToCircle('circle-1'))

      let ok: boolean | undefined
      await act(async () => {
        ok = await result.current.submit(input)
      })

      expect(ok).toBe(true)
      expect(mockInit).not.toHaveBeenCalled()
      expect(mockFetch).not.toHaveBeenCalled()
      expect(mockMutateAsync).toHaveBeenCalledWith({ id: 'circle-1' })
    })

    it('モック有効でも、本番ビルドでは友だち確認と GAS への書き込みをする', async () => {
      vi.stubEnv('VITE_DEV_LINE_MOCK', 'true')
      vi.stubEnv('DEV', false)
      const { result } = renderHook(() => useApplyToCircle('circle-1'))

      await act(() => result.current.submit(input))

      expect(mockGetFriendship).toHaveBeenCalled()
      expect(mockFetch).toHaveBeenCalled()
    })
  })

  describe('正常系', () => {
    it('本名・学籍番号は ID トークン・サークル ID と一緒に GAS へだけ送る', async () => {
      const { result } = renderHook(() => useApplyToCircle('circle-1'))

      await act(() => result.current.submit(input))

      const [url, init] = mockFetch.mock.calls[0]
      expect(url).toBe('https://gas.example/exec')
      expect(JSON.parse(init.body)).toEqual({
        id_token: 'id-token',
        circle_key: 'circle-1',
        real_name: '山田太郎',
        student_id: '2023001',
      })
    })

    it('バックエンドには本名・学籍番号を送らず、サークル ID だけで申請する', async () => {
      const { result } = renderHook(() => useApplyToCircle('circle-1'))

      await act(() => result.current.submit(input))

      expect(mockMutateAsync).toHaveBeenCalledWith({ id: 'circle-1' })
    })

    it('GAS の書き込みが終わってからバックエンドへ申請する', async () => {
      const order: string[] = []
      mockFetch.mockImplementation(async () => (order.push('gas'), gasOk()))
      mockMutateAsync.mockImplementation(async () => order.push('backend'))
      const { result } = renderHook(() => useApplyToCircle('circle-1'))

      await act(() => result.current.submit(input))

      expect(order).toEqual(['gas', 'backend'])
    })

    it('両方成功したら true を返す', async () => {
      const { result } = renderHook(() => useApplyToCircle('circle-1'))

      let ok: boolean | undefined
      await act(async () => {
        ok = await result.current.submit(input)
      })

      expect(ok).toBe(true)
    })
  })

  describe('異常系', () => {
    it('公式 LINE を友だち追加していないときは何も送らず、友だち追加を求める', async () => {
      mockGetFriendship.mockResolvedValue({ friendFlag: false })
      const { result } = renderHook(() => useApplyToCircle('circle-1'))

      let ok: boolean | undefined
      await act(async () => {
        ok = await result.current.submit(input)
      })

      expect(ok).toBe(false)
      expect(result.current.friendRequired).toBe(true)
      expect(mockFetch).not.toHaveBeenCalled()
      expect(mockMutateAsync).not.toHaveBeenCalled()
      expect(mockNotifyError).toHaveBeenCalled()
    })

    it('GAS が失敗したらバックエンドを呼ばずエラー通知する', async () => {
      mockFetch.mockResolvedValue(gasError())
      const { result } = renderHook(() => useApplyToCircle('circle-1'))

      let ok: boolean | undefined
      await act(async () => {
        ok = await result.current.submit(input)
      })

      expect(ok).toBe(false)
      expect(mockMutateAsync).not.toHaveBeenCalled()
      expect(mockNotifyError).toHaveBeenCalled()
    })

    it('ID トークンが取れないときは何も送らずエラー通知する', async () => {
      mockGetIDToken.mockReturnValue(null)
      const { result } = renderHook(() => useApplyToCircle('circle-1'))

      await act(() => result.current.submit(input))

      expect(mockFetch).not.toHaveBeenCalled()
      expect(mockMutateAsync).not.toHaveBeenCalled()
      expect(mockNotifyError).toHaveBeenCalled()
    })

    it('GAS の URL が未設定なら何も送らずエラー通知する', async () => {
      vi.stubEnv('VITE_GAS_CIRCLE_SHEET_URL', '')
      const { result } = renderHook(() => useApplyToCircle('circle-1'))

      await act(() => result.current.submit(input))

      expect(mockFetch).not.toHaveBeenCalled()
      expect(mockNotifyError).toHaveBeenCalled()
    })

    it('バックエンドが失敗したらエラー通知して false を返す', async () => {
      mockMutateAsync.mockRejectedValue(new Error('500'))
      const { result } = renderHook(() => useApplyToCircle('circle-1'))

      let ok: boolean | undefined
      await act(async () => {
        ok = await result.current.submit(input)
      })

      expect(ok).toBe(false)
      expect(mockNotifyError).toHaveBeenCalled()
    })
  })
})
