import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { renderHook } from '@testing-library/react'
import { describe, it, expect, vi, beforeEach } from 'vitest'
import type { ReactNode } from 'react'
import { useCircles } from './useCircles'

const { mockUseListCircles, mockUseCreateCircle, mockGetListCirclesQueryKey, mockMutate } = vi.hoisted(() => ({
  mockUseListCircles: vi.fn(),
  mockUseCreateCircle: vi.fn(),
  mockGetListCirclesQueryKey: vi.fn(),
  mockMutate: vi.fn(),
}))

type HookState = {
  circles:
    | Array<{
        id: string
        name: string
        description: string
        application_form_url: string
        created_at: string
        updated_at: string
      }>
    | undefined
  isLoading: boolean
  isCreating: boolean
}

let state: HookState
let lastCreateOptions: { mutation?: { onSuccess?: () => void } } | undefined

vi.mock('@eiger/gen', () => ({
  useListCircles: () => mockUseListCircles(),
  useCreateCircle: (options: { mutation?: { onSuccess?: () => void } }) => mockUseCreateCircle(options),
  getListCirclesQueryKey: () => mockGetListCirclesQueryKey(),
}))

function createWrapper(queryClient: QueryClient) {
  return function Wrapper({ children }: { children: ReactNode }) {
    return <QueryClientProvider client={queryClient}>{children}</QueryClientProvider>
  }
}

describe('useCircles', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    state = {
      circles: [
        {
          id: 'c1',
          name: 'サークルA',
          description: '説明',
          application_form_url: 'https://example.com',
          created_at: '2026-01-01T00:00:00Z',
          updated_at: '2026-01-02T00:00:00Z',
        },
      ],
      isLoading: false,
      isCreating: false,
    }
    mockUseListCircles.mockImplementation(() => ({ data: state.circles, isLoading: state.isLoading }))
    mockUseCreateCircle.mockImplementation((options) => {
      lastCreateOptions = options
      return { mutate: mockMutate, isPending: state.isCreating }
    })
    mockGetListCirclesQueryKey.mockReturnValue(['circles'])
  })

  describe('正常系', () => {
    it('API のサークルを Circle[]（camelCase）に変換して返す', () => {
      // Arrange
      const queryClient = new QueryClient()

      // Act
      const { result } = renderHook(() => useCircles(), { wrapper: createWrapper(queryClient) })

      // Assert
      expect(result.current.circles).toEqual([
        {
          id: 'c1',
          name: 'サークルA',
          description: '説明',
          applicationFormUrl: 'https://example.com',
          createdAt: '2026-01-01T00:00:00Z',
          updatedAt: '2026-01-02T00:00:00Z',
        },
      ])
    })

    it('createCircle で入力を snake_case に変換して mutate する', () => {
      // Arrange
      const queryClient = new QueryClient()
      const { result } = renderHook(() => useCircles(), { wrapper: createWrapper(queryClient) })

      // Act
      result.current.createCircle({
        name: '新規サークル',
        description: '説明',
        applicationFormUrl: 'https://form.example.com',
        spreadsheetId: 'sheet-1',
      })

      // Assert
      expect(mockMutate).toHaveBeenCalledWith(
        {
          data: {
            name: '新規サークル',
            description: '説明',
            application_form_url: 'https://form.example.com',
            spreadsheet_id: 'sheet-1',
          },
        },
        expect.any(Object),
      )
    })

    it('作成成功時にサークル一覧のクエリを無効化する', () => {
      // Arrange
      mockMutate.mockImplementation((_vars, options) => {
        lastCreateOptions?.mutation?.onSuccess?.()
        options?.onSuccess?.()
      })
      const queryClient = new QueryClient()
      const invalidateSpy = vi.spyOn(queryClient, 'invalidateQueries')
      const onSuccess = vi.fn()
      const { result } = renderHook(() => useCircles(), { wrapper: createWrapper(queryClient) })

      // Act
      result.current.createCircle(
        {
          name: '新規サークル',
          description: '説明',
          applicationFormUrl: 'https://form.example.com',
          spreadsheetId: 'sheet-1',
        },
        { onSuccess },
      )

      // Assert
      expect(invalidateSpy).toHaveBeenCalledWith({ queryKey: ['circles'] })
    })

    it('作成成功時に onSuccess を呼ぶ', () => {
      // Arrange
      mockMutate.mockImplementation((_vars, options) => {
        lastCreateOptions?.mutation?.onSuccess?.()
        options?.onSuccess?.()
      })
      const queryClient = new QueryClient()
      const onSuccess = vi.fn()
      const { result } = renderHook(() => useCircles(), { wrapper: createWrapper(queryClient) })

      // Act
      result.current.createCircle(
        {
          name: '新規サークル',
          description: '説明',
          applicationFormUrl: 'https://form.example.com',
          spreadsheetId: 'sheet-1',
        },
        { onSuccess },
      )

      // Assert
      expect(onSuccess).toHaveBeenCalledTimes(1)
    })
  })

  describe('異常系', () => {
    it('データ未取得のとき circles は空配列になる', () => {
      // Arrange
      state.circles = undefined
      const queryClient = new QueryClient()

      // Act
      const { result } = renderHook(() => useCircles(), { wrapper: createWrapper(queryClient) })

      // Assert
      expect(result.current.circles).toEqual([])
    })
  })
})
