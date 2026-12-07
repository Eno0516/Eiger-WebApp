import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { renderHook } from '@testing-library/react'
import { describe, it, expect, vi, beforeEach } from 'vitest'
import type { ReactNode } from 'react'
import { useEvents } from './useEvents'

const { mockUseListEvents, mockUseCreateEvent, mockGetListEventsQueryKey, mockMutate } = vi.hoisted(() => ({
  mockUseListEvents: vi.fn(),
  mockUseCreateEvent: vi.fn(),
  mockGetListEventsQueryKey: vi.fn(),
  mockMutate: vi.fn(),
}))

type HookState = {
  events:
    | Array<{
        id: string
        circle_id: string
        title: string
        date: string
        description: string
        form_id: string | null
        liff_url: string
        line_group_url: string
        confirmed_at: string | null
        created_at: string
      }>
    | undefined
  isLoading: boolean
  isCreating: boolean
}

let state: HookState
let lastCreateOptions: { mutation?: { onSuccess?: () => void } } | undefined

vi.mock('@eiger/gen', () => ({
  useListEvents: (circleId: string) => mockUseListEvents(circleId),
  useCreateEvent: (options: { mutation?: { onSuccess?: () => void } }) => mockUseCreateEvent(options),
  getListEventsQueryKey: (circleId: string) => mockGetListEventsQueryKey(circleId),
}))

function createWrapper(queryClient: QueryClient) {
  return function Wrapper({ children }: { children: ReactNode }) {
    return <QueryClientProvider client={queryClient}>{children}</QueryClientProvider>
  }
}

describe('useEvents', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    state = {
      events: [
        {
          id: 'event-1',
          circle_id: 'circle-1',
          title: 'イベントA',
          date: '2026-05-01T00:00:00Z',
          description: '説明',
          form_id: null,
          liff_url: 'https://liff.example.com',
          line_group_url: 'https://line.example.com',
          confirmed_at: null,
          created_at: '2026-04-01T00:00:00Z',
        },
      ],
      isLoading: false,
      isCreating: false,
    }
    mockUseListEvents.mockImplementation(() => ({ data: state.events, isLoading: state.isLoading }))
    mockUseCreateEvent.mockImplementation((options) => {
      lastCreateOptions = options
      return { mutate: mockMutate, isPending: state.isCreating }
    })
    mockGetListEventsQueryKey.mockImplementation((circleId: string) => ['events', circleId])
  })

  describe('正常系', () => {
    it('API のイベントを Event[]（date は YYYY-MM-DD）に変換して返す', () => {
      // Arrange
      const queryClient = new QueryClient()

      // Act
      const { result } = renderHook(() => useEvents('circle-1'), {
        wrapper: createWrapper(queryClient),
      })

      // Assert
      expect(result.current.events[0]).toMatchObject({
        id: 'event-1',
        circleId: 'circle-1',
        date: '2026-05-01',
      })
    })

    it('createEvent で date を ISO 形式（T00:00:00Z）にして mutate する', () => {
      // Arrange
      const queryClient = new QueryClient()
      const { result } = renderHook(() => useEvents('circle-1'), {
        wrapper: createWrapper(queryClient),
      })

      // Act
      result.current.createEvent({
        title: '新規イベント',
        date: '2026-08-15',
        description: '説明',
        formId: null,
        liffUrl: 'https://liff.example.com',
        lineGroupUrl: 'https://line.example.com',
      })

      // Assert
      expect(mockMutate).toHaveBeenCalledWith(
        {
          circleId: 'circle-1',
          data: {
            title: '新規イベント',
            date: '2026-08-15T00:00:00Z',
            description: '説明',
            form_id: null,
            liff_url: 'https://liff.example.com',
            line_group_url: 'https://line.example.com',
          },
        },
        expect.any(Object),
      )
    })

    it('作成成功時にイベント一覧のクエリを無効化する', () => {
      // Arrange
      mockMutate.mockImplementation((_vars, options) => {
        lastCreateOptions?.mutation?.onSuccess?.()
        options?.onSuccess?.()
      })
      const queryClient = new QueryClient()
      const invalidateSpy = vi.spyOn(queryClient, 'invalidateQueries')
      const onSuccess = vi.fn()
      const { result } = renderHook(() => useEvents('circle-1'), {
        wrapper: createWrapper(queryClient),
      })

      // Act
      result.current.createEvent(
        {
          title: '新規イベント',
          date: '2026-08-15',
          description: '説明',
          formId: null,
          liffUrl: 'https://liff.example.com',
          lineGroupUrl: 'https://line.example.com',
        },
        { onSuccess },
      )

      // Assert
      expect(invalidateSpy).toHaveBeenCalledWith({ queryKey: ['events', 'circle-1'] })
    })

    it('作成成功時に onSuccess を呼ぶ', () => {
      // Arrange
      mockMutate.mockImplementation((_vars, options) => {
        lastCreateOptions?.mutation?.onSuccess?.()
        options?.onSuccess?.()
      })
      const queryClient = new QueryClient()
      const onSuccess = vi.fn()
      const { result } = renderHook(() => useEvents('circle-1'), {
        wrapper: createWrapper(queryClient),
      })

      // Act
      result.current.createEvent(
        {
          title: '新規イベント',
          date: '2026-08-15',
          description: '説明',
          formId: null,
          liffUrl: 'https://liff.example.com',
          lineGroupUrl: 'https://line.example.com',
        },
        { onSuccess },
      )

      // Assert
      expect(onSuccess).toHaveBeenCalledTimes(1)
    })
  })

  describe('異常系', () => {
    it('circleId が空のとき createEvent しても mutate は呼ばれない', () => {
      // Arrange
      const queryClient = new QueryClient()
      const { result } = renderHook(() => useEvents(''), {
        wrapper: createWrapper(queryClient),
      })

      // Act
      result.current.createEvent({
        title: '新規イベント',
        date: '2026-08-15',
        description: '説明',
        formId: null,
        liffUrl: 'https://liff.example.com',
        lineGroupUrl: 'https://line.example.com',
      })

      // Assert
      expect(mockMutate).not.toHaveBeenCalled()
    })
  })
})
