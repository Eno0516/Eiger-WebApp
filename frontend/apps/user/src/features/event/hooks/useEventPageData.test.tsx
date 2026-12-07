import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { renderHook, act } from '@testing-library/react'
import { describe, it, expect, vi, beforeEach } from 'vitest'
import type { ReactNode } from 'react'
import { useEventPageData } from './useEventPageData'

const {
  mockUseListEvents,
  mockUseGetMyEventParticipation,
  mockUseListConfirmedMembers,
  mockUseApplyEvent,
  mockGetMyEventParticipationQueryKey,
  mockMutate,
} = vi.hoisted(() => ({
  mockUseListEvents: vi.fn(),
  mockUseGetMyEventParticipation: vi.fn(),
  mockUseListConfirmedMembers: vi.fn(),
  mockUseApplyEvent: vi.fn(),
  mockGetMyEventParticipationQueryKey: vi.fn(),
  mockMutate: vi.fn(),
}))

type HookState = {
  events: Array<{
    id: string
    circle_id: string
    title: string
    date: string
    description: string
    liff_url: string
    line_group_url: string
    confirmed_at: string | null
  }> | undefined
  myStatus: { status: 'none' | 'applied' | 'confirmed' | 'rejected' } | undefined
  confirmed: Array<{ user_id: string }> | undefined
  isEventsLoading: boolean
  isStatusLoading: boolean
  isConfirmedLoading: boolean
  isApplying: boolean
}

let state: HookState
let lastApplyOptions: { mutation?: { onSuccess?: () => void } } | undefined

vi.mock('@eiger/gen', () => ({
  useListEvents: (circleId: string) => mockUseListEvents(circleId),
  useGetMyEventParticipation: (eventId: string) => mockUseGetMyEventParticipation(eventId),
  useListConfirmedMembers: (eventId: string) => mockUseListConfirmedMembers(eventId),
  useApplyEvent: (options: { mutation?: { onSuccess?: () => void } }) => mockUseApplyEvent(options),
  getGetMyEventParticipationQueryKey: (eventId: string) => mockGetMyEventParticipationQueryKey(eventId),
}))

function createWrapper(queryClient: QueryClient) {
  return function Wrapper({ children }: { children: ReactNode }) {
    return <QueryClientProvider client={queryClient}>{children}</QueryClientProvider>
  }
}

describe('useEventPageData', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    state = {
      events: [
        {
          id: 'event-1',
          circle_id: 'circle-1',
          title: 'イベントA',
          date: '2026-07-15T00:00:00Z',
          description: '説明',
          liff_url: 'https://liff.example.com',
          line_group_url: 'https://line.me/R/ti/g/example',
          confirmed_at: null,
        },
      ],
      myStatus: { status: 'applied' },
      confirmed: [{ user_id: 'u1' }, { user_id: 'u2' }],
      isEventsLoading: false,
      isStatusLoading: false,
      isConfirmedLoading: false,
      isApplying: false,
    }

    mockUseListEvents.mockImplementation(() => ({ data: state.events, isLoading: state.isEventsLoading }))
    mockUseGetMyEventParticipation.mockImplementation(() => ({
      data: state.myStatus,
      isLoading: state.isStatusLoading,
    }))
    mockUseListConfirmedMembers.mockImplementation(() => ({
      data: state.confirmed,
      isLoading: state.isConfirmedLoading,
    }))
    mockUseApplyEvent.mockImplementation((options) => {
      lastApplyOptions = options
      return { mutate: mockMutate, isPending: state.isApplying }
    })
    mockGetMyEventParticipationQueryKey.mockImplementation((eventId: string) => ['my-status', eventId])
  })

  describe('正常系', () => {
    it('サークル ID を渡してイベント一覧を取得する', () => {
      // Arrange
      const queryClient = new QueryClient()

      // Act
      renderHook(() => useEventPageData('circle-1', 'event-1'), { wrapper: createWrapper(queryClient) })

      // Assert
      expect(mockUseListEvents).toHaveBeenCalledWith('circle-1')
    })

    it('イベント ID を渡して自分の参加状況を取得する', () => {
      // Arrange
      const queryClient = new QueryClient()

      // Act
      renderHook(() => useEventPageData('circle-1', 'event-1'), { wrapper: createWrapper(queryClient) })

      // Assert
      expect(mockUseGetMyEventParticipation).toHaveBeenCalledWith('event-1')
    })

    it('イベント ID を渡して確定メンバーを取得する', () => {
      // Arrange
      const queryClient = new QueryClient()

      // Act
      renderHook(() => useEventPageData('circle-1', 'event-1'), { wrapper: createWrapper(queryClient) })

      // Assert
      expect(mockUseListConfirmedMembers).toHaveBeenCalledWith('event-1')
    })

    it('API のイベントを EventDetail（date は YYYY-MM-DD）に変換して返す', () => {
      // Arrange
      const queryClient = new QueryClient()

      // Act
      const { result } = renderHook(() => useEventPageData('circle-1', 'event-1'), {
        wrapper: createWrapper(queryClient),
      })

      // Assert
      expect(result.current.event).toEqual({
        id: 'event-1',
        circleId: 'circle-1',
        title: 'イベントA',
        date: '2026-07-15',
        description: '説明',
        liffUrl: 'https://liff.example.com',
        lineGroupUrl: 'https://line.me/R/ti/g/example',
        confirmedAt: null,
      })
    })

    it('参加状況が未取得のとき myStatus は none になる', () => {
      // Arrange
      state.myStatus = undefined
      const queryClient = new QueryClient()

      // Act
      const { result } = renderHook(() => useEventPageData('circle-1', 'event-1'), {
        wrapper: createWrapper(queryClient),
      })

      // Assert
      expect(result.current.myStatus).toBe('none')
    })

    it('確定メンバーを ConfirmedMember[] に変換して返す', () => {
      // Arrange
      const queryClient = new QueryClient()

      // Act
      const { result } = renderHook(() => useEventPageData('circle-1', 'event-1'), {
        wrapper: createWrapper(queryClient),
      })

      // Assert
      expect(result.current.confirmedMembers).toEqual([{ userId: 'u1' }, { userId: 'u2' }])
    })

    it('いずれかの取得中は isLoading が true になる', () => {
      // Arrange
      state.isConfirmedLoading = true
      const queryClient = new QueryClient()

      // Act
      const { result } = renderHook(() => useEventPageData('circle-1', 'event-1'), {
        wrapper: createWrapper(queryClient),
      })

      // Assert
      expect(result.current.isLoading).toBe(true)
    })

    it('apply を呼ぶと useApplyEvent の mutate が eventId 付きで呼ばれる', () => {
      // Arrange
      const queryClient = new QueryClient()
      const { result } = renderHook(() => useEventPageData('circle-1', 'event-1'), {
        wrapper: createWrapper(queryClient),
      })

      // Act
      act(() => {
        result.current.apply()
      })

      // Assert
      expect(mockMutate).toHaveBeenCalledWith({ id: 'event-1' })
    })

    it('申請成功後に参加状況のクエリが無効化される', () => {
      // Arrange
      mockMutate.mockImplementation(() => {
        lastApplyOptions?.mutation?.onSuccess?.()
      })
      const queryClient = new QueryClient()
      const invalidateSpy = vi.spyOn(queryClient, 'invalidateQueries')
      const { result } = renderHook(() => useEventPageData('circle-1', 'event-1'), {
        wrapper: createWrapper(queryClient),
      })

      // Act
      act(() => {
        result.current.apply()
      })

      // Assert
      expect(invalidateSpy).toHaveBeenCalledWith({ queryKey: ['my-status', 'event-1'] })
    })
  })

  describe('異常系', () => {
    it('一覧に該当イベントがないとき event は null になる', () => {
      // Arrange
      state.events = []
      const queryClient = new QueryClient()

      // Act
      const { result } = renderHook(() => useEventPageData('circle-1', 'event-1'), {
        wrapper: createWrapper(queryClient),
      })

      // Assert
      expect(result.current.event).toBeNull()
    })

    it('eventId が空のとき apply しても mutate は呼ばれない', () => {
      // Arrange
      const queryClient = new QueryClient()
      const { result } = renderHook(() => useEventPageData('circle-1', ''), {
        wrapper: createWrapper(queryClient),
      })

      // Act
      act(() => {
        result.current.apply()
      })

      // Assert
      expect(mockMutate).not.toHaveBeenCalled()
    })
  })
})
